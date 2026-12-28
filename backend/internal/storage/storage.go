// Package storage хранит расходы в SQLite.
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

// Store читает и записывает расходы.
type Store struct {
	db *sql.DB
}

// Open открывает файл базы, при необходимости создаёт его и применяет миграции.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("creating database directory: %w", err)
	}

	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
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

	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("reading migrations: %w", err)
	}
	defer source.Close()

	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return fmt.Errorf("preparing migrations: %w", err)
	}
	// migrator.Close не вызываем: он закрыл бы и само соединение с базой.
	migrator, err := migrate.NewWithInstance("iofs", source, "sqlite", driver)
	if err != nil {
		return fmt.Errorf("preparing migrations: %w", err)
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("applying migrations: %w", err)
	}
	return nil
}

// Close закрывает базу.
func (s *Store) Close() error {
	return s.db.Close()
}

// List возвращает все расходы, начиная с самых новых.
func (s *Store) List(ctx context.Context) ([]expense.Expense, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, amount_minor, category, spent_on, note
		 FROM expenses
		 ORDER BY spent_on DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("querying expenses: %w", err)
	}
	defer rows.Close()

	expenses := []expense.Expense{}
	for rows.Next() {
		var e expense.Expense
		if err := rows.Scan(&e.ID, &e.AmountMinor, &e.Category, &e.SpentOn, &e.Note); err != nil {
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
		`INSERT INTO expenses (amount_minor, category, spent_on, note) VALUES (?, ?, ?, ?)`,
		draft.AmountMinor, draft.Category, draft.SpentOn, draft.Note)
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
		`UPDATE expenses SET amount_minor = ?, category = ?, spent_on = ?, note = ? WHERE id = ?`,
		e.AmountMinor, e.Category, e.SpentOn, e.Note, e.ID)
	if err != nil {
		return fmt.Errorf("updating expense %d: %w", e.ID, err)
	}
	return requireAffected(result, e.ID)
}

// Delete удаляет расход. Если его нет, возвращает expense.ErrNotFound.
func (s *Store) Delete(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM expenses WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting expense %d: %w", id, err)
	}
	return requireAffected(result, id)
}

// requireAffected возвращает expense.ErrNotFound, если запрос не затронул ни одной строки.
func requireAffected(result sql.Result, id int64) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("counting affected rows for expense %d: %w", id, err)
	}
	if affected == 0 {
		return expense.ErrNotFound
	}
	return nil
}
