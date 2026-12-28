// Package storage хранит расходы и категории в SQLite.
package storage

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite" // драйвер "sqlite" для database/sql

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store читает и записывает расходы и категории.
type Store struct {
	db *sql.DB
}

// Open открывает файл базы, при необходимости создаёт его и применяет миграции.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("creating database directory: %w", err)
	}

	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	// SQLite допускает одного писателя: одно соединение исключает конфликты блокировок.
	db.SetMaxOpenConns(1)

	if err := prepare(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Store{db: db}, nil
}

func prepare(ctx context.Context, db *sql.DB) error {
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}

	migrator, err := newMigrator(db)
	if err != nil {
		return err
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("applying migrations: %w", err)
	}
	return nil
}

// newMigrator готовит миграции. Закрывать его не нужно: Close закрыл бы и саму базу.
func newMigrator(db *sql.DB) (*migrate.Migrate, error) {
	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("reading migrations: %w", err)
	}
	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return nil, fmt.Errorf("preparing migrations: %w", err)
	}
	migrator, err := migrate.NewWithInstance("iofs", source, "sqlite", driver)
	if err != nil {
		return nil, fmt.Errorf("preparing migrations: %w", err)
	}
	return migrator, nil
}

// Close закрывает базу.
func (s *Store) Close() error {
	return s.db.Close()
}

// List возвращает все расходы, начиная с самых новых.
func (s *Store) List(ctx context.Context) ([]expense.Expense, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, amount_minor, category_id, spent_on, note
		 FROM expenses
		 ORDER BY spent_on DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("querying expenses: %w", err)
	}
	defer rows.Close()

	expenses := []expense.Expense{}
	for rows.Next() {
		var e expense.Expense
		if err := rows.Scan(&e.ID, &e.AmountMinor, &e.CategoryID, &e.SpentOn, &e.Note); err != nil {
			return nil, fmt.Errorf("scanning expense: %w", err)
		}
		expenses = append(expenses, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating expenses: %w", err)
	}
	return expenses, nil
}

// Create сохраняет расход и возвращает его вместе с присвоенным ID.
func (s *Store) Create(ctx context.Context, draft expense.Draft) (expense.Expense, error) {
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO expenses (amount_minor, category_id, spent_on, note) VALUES (?, ?, ?, ?)`,
		draft.AmountMinor, draft.CategoryID, draft.SpentOn, draft.Note)
	if isForeignKeyError(err) {
		return expense.Expense{}, unknownCategory(draft)
	}
	if err != nil {
		return expense.Expense{}, fmt.Errorf("inserting expense: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return expense.Expense{}, fmt.Errorf("reading expense id: %w", err)
	}
	return expense.Expense{ID: id, Draft: draft}, nil
}

// Update заменяет данные расхода с тем же ID. Если его нет, возвращает expense.ErrNotFound.
func (s *Store) Update(ctx context.Context, e expense.Expense) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE expenses SET amount_minor = ?, category_id = ?, spent_on = ?, note = ? WHERE id = ?`,
		e.AmountMinor, e.CategoryID, e.SpentOn, e.Note, e.ID)
	if isForeignKeyError(err) {
		return unknownCategory(e.Draft)
	}
	if err != nil {
		return fmt.Errorf("updating expense %d: %w", e.ID, err)
	}
	return requireAffected(result, expense.ErrNotFound)
}

// Delete удаляет расход. Если его нет, возвращает expense.ErrNotFound.
func (s *Store) Delete(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM expenses WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting expense %d: %w", id, err)
	}
	return requireAffected(result, expense.ErrNotFound)
}

// unknownCategory описывает ссылку на категорию, которой нет.
func unknownCategory(draft expense.Draft) error {
	return fmt.Errorf("%w: category %d does not exist", expense.ErrInvalid, draft.CategoryID)
}

// requireAffected возвращает notFound, если запрос не затронул ни одной строки.
func requireAffected(result sql.Result, notFound error) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("counting affected rows: %w", err)
	}
	if affected == 0 {
		return notFound
	}
	return nil
}
