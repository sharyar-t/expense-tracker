package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

// querier — общая часть *sql.DB и *sql.Tx.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// ListCategories возвращает все категории в порядке создания.
func (s *Store) ListCategories(ctx context.Context) ([]expense.Category, error) {
	return listCategories(ctx, s.db)
}

func listCategories(ctx context.Context, q querier) ([]expense.Category, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name FROM categories ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("querying categories: %w", err)
	}
	defer rows.Close()

	categories := []expense.Category{}
	for rows.Next() {
		var c expense.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, fmt.Errorf("scanning category: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating categories: %w", err)
	}
	return categories, nil
}

// CreateCategory добавляет категорию.
// Если такое название уже есть, возвращает expense.ErrCategoryExists.
func (s *Store) CreateCategory(ctx context.Context, name string) (expense.Category, error) {
	category := expense.Category{Name: name}
	err := s.withUniqueName(ctx, category, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO categories (name) VALUES (?)`, name)
		if err != nil {
			return fmt.Errorf("inserting category: %w", err)
		}
		if category.ID, err = result.LastInsertId(); err != nil {
			return fmt.Errorf("reading category id: %w", err)
		}
		return nil
	})
	if err != nil {
		return expense.Category{}, err
	}
	return category, nil
}

// RenameCategory меняет название категории с тем же ID.
// Возвращает expense.ErrCategoryNotFound или expense.ErrCategoryExists.
func (s *Store) RenameCategory(ctx context.Context, category expense.Category) error {
	return s.withUniqueName(ctx, category, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE categories SET name = ? WHERE id = ?`, category.Name, category.ID)
		if err != nil {
			return fmt.Errorf("renaming category %d: %w", category.ID, err)
		}
		return requireAffected(result, expense.ErrCategoryNotFound)
	})
}

// withUniqueName выполняет запись в транзакции, если название не занято другой категорией.
// Регистр сравнивается в Go: SQLite без расширений не знает регистра кириллицы.
func (s *Store) withUniqueName(ctx context.Context, category expense.Category, write func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // после Commit ничего не делает

	existing, err := listCategories(ctx, tx)
	if err != nil {
		return err
	}
	for _, c := range existing {
		if c.ID != category.ID && strings.EqualFold(c.Name, category.Name) {
			return expense.ErrCategoryExists
		}
	}

	if err := write(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing category: %w", err)
	}
	return nil
}

// DeleteCategory удаляет категорию без расходов.
// Возвращает expense.ErrCategoryNotFound или expense.ErrCategoryInUse.
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM categories WHERE id = ?`, id)
	if isForeignKeyError(err) {
		return expense.ErrCategoryInUse
	}
	if err != nil {
		return fmt.Errorf("deleting category %d: %w", id, err)
	}
	return requireAffected(result, expense.ErrCategoryNotFound)
}

func isForeignKeyError(err error) bool {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	return ok && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}
