package storage

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

func TestStoreCategories(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openStore(t, filepath.Join(t.TempDir(), "test.db"))

	gifts, err := store.CreateCategory(ctx, "Подарки")
	if err != nil {
		t.Fatalf("creating category: %v", err)
	}
	if _, err := store.CreateCategory(ctx, "подарки"); !errors.Is(err, expense.ErrCategoryExists) {
		t.Errorf("creating duplicate: error = %v, want ErrCategoryExists", err)
	}

	if err := store.RenameCategory(ctx, expense.Category{ID: gifts.ID, Name: "кафе"}); !errors.Is(err, expense.ErrCategoryExists) {
		t.Errorf("renaming to taken name: error = %v, want ErrCategoryExists", err)
	}
	if err := store.RenameCategory(ctx, expense.Category{ID: 999, Name: "Нет такой"}); !errors.Is(err, expense.ErrCategoryNotFound) {
		t.Errorf("renaming missing: error = %v, want ErrCategoryNotFound", err)
	}
	// Смена только регистра не конфликтует с самой категорией.
	gifts.Name = "ПОДАРКИ"
	if err := store.RenameCategory(ctx, gifts); err != nil {
		t.Errorf("renaming: %v", err)
	}

	draft := expense.Draft{AmountMinor: 100, CategoryID: gifts.ID, SpentOn: "2026-12-28"}
	created, err := store.Create(ctx, draft)
	if err != nil {
		t.Fatalf("creating expense: %v", err)
	}
	if err := store.DeleteCategory(ctx, gifts.ID); !errors.Is(err, expense.ErrCategoryInUse) {
		t.Errorf("deleting used: error = %v, want ErrCategoryInUse", err)
	}

	categories, err := store.ListCategories(ctx)
	if err != nil {
		t.Fatalf("listing categories: %v", err)
	}
	if !slices.Contains(categories, gifts) {
		t.Errorf("categories %+v do not contain %+v", categories, gifts)
	}

	if err := store.Delete(ctx, created.ID); err != nil {
		t.Fatalf("deleting expense: %v", err)
	}
	if err := store.DeleteCategory(ctx, gifts.ID); err != nil {
		t.Errorf("deleting unused: %v", err)
	}
	if err := store.DeleteCategory(ctx, gifts.ID); !errors.Is(err, expense.ErrCategoryNotFound) {
		t.Errorf("deleting missing: error = %v, want ErrCategoryNotFound", err)
	}
}

func TestStoreRejectsUnknownCategory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openStore(t, filepath.Join(t.TempDir(), "test.db"))

	draft := expense.Draft{AmountMinor: 100, CategoryID: 2, SpentOn: "2026-12-28"}
	created, err := store.Create(ctx, draft)
	if err != nil {
		t.Fatalf("creating expense: %v", err)
	}

	draft.CategoryID = 999
	if _, err := store.Create(ctx, draft); !errors.Is(err, expense.ErrInvalid) {
		t.Errorf("creating: error = %v, want ErrInvalid", err)
	}
	created.CategoryID = 999
	if err := store.Update(ctx, created); !errors.Is(err, expense.ErrInvalid) {
		t.Errorf("updating: error = %v, want ErrInvalid", err)
	}
}

func TestCategoryMigrationKeepsExpenses(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "test.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	migrator, err := newMigrator(db)
	if err != nil {
		t.Fatalf("preparing migrations: %v", err)
	}
	if err := migrator.Migrate(1); err != nil {
		t.Fatalf("migrating to version 1: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses (id, amount_minor, category, spent_on, note) VALUES
			(3, 100, 'Кафе', '2026-12-01', 'обед'),
			(5, 200, 'Подарки', '2026-12-02', ''),
			(8, 300, 'Подарки', '2026-12-03', '')`); err != nil {
		t.Fatalf("inserting old expenses: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("closing database: %v", err)
	}

	store := openStore(t, path)
	categories, err := store.ListCategories(ctx)
	if err != nil {
		t.Fatalf("listing categories: %v", err)
	}
	names := map[int64]string{}
	for _, c := range categories {
		names[c.ID] = c.Name
	}
	if len(categories) != 7 {
		t.Errorf("got %d categories, want 6 default and 1 custom", len(categories))
	}

	expenses, err := store.List(ctx)
	if err != nil {
		t.Fatalf("listing expenses: %v", err)
	}
	type row struct {
		id, amount     int64
		category, date string
		note           string
	}
	var got []row
	for _, e := range expenses {
		got = append(got, row{e.ID, e.AmountMinor, names[e.CategoryID], e.SpentOn, e.Note})
	}
	want := []row{
		{8, 300, "Подарки", "2026-12-03", ""},
		{5, 200, "Подарки", "2026-12-02", ""},
		{3, 100, "Кафе", "2026-12-01", "обед"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}

	// Откат возвращает прежнюю схему вместе с данными.
	back, err := newMigrator(store.db)
	if err != nil {
		t.Fatalf("preparing migrations: %v", err)
	}
	if err := back.Migrate(1); err != nil {
		t.Fatalf("migrating back: %v", err)
	}
	var count int
	if err := store.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses WHERE category = 'Подарки'`).Scan(&count); err != nil {
		t.Fatalf("counting old expenses: %v", err)
	}
	if count != 2 {
		t.Errorf("got %d expenses after rollback, want 2", count)
	}
}
