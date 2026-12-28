package storage

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

func openStore(t *testing.T, path string) *Store {
	t.Helper()
	store, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestStoreCreateListDelete(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openStore(t, filepath.Join(t.TempDir(), "test.db"))

	var ids []int64
	for _, date := range []string{"2026-12-01", "2026-12-28", "2026-12-28"} {
		created, err := store.Create(ctx, expense.Draft{AmountMinor: 1250, Category: "Кафе", SpentOn: date, Note: "обед"})
		if err != nil {
			t.Fatalf("creating expense: %v", err)
		}
		ids = append(ids, created.ID)
	}

	if err := store.Delete(ctx, ids[1]); err != nil {
		t.Fatalf("deleting expense: %v", err)
	}
	if err := store.Delete(ctx, ids[1]); !errors.Is(err, expense.ErrNotFound) {
		t.Errorf("second delete error = %v, want ErrNotFound", err)
	}

	got, err := store.List(ctx)
	if err != nil {
		t.Fatalf("listing expenses: %v", err)
	}
	want := []expense.Expense{
		{ID: ids[2], Draft: expense.Draft{AmountMinor: 1250, Category: "Кафе", SpentOn: "2026-12-28", Note: "обед"}},
		{ID: ids[0], Draft: expense.Draft{AmountMinor: 1250, Category: "Кафе", SpentOn: "2026-12-01", Note: "обед"}},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOpenKeepsDataAfterReopen(t *testing.T) {
	t.Parallel()
	// Пробел и # проверяют экранирование пути, вложенная папка — её создание.
	path := filepath.Join(t.TempDir(), "my data #1", "test.db")

	first := openStore(t, path)
	if _, err := first.Create(t.Context(), expense.Draft{AmountMinor: 1, Category: "Кафе", SpentOn: "2026-12-28"}); err != nil {
		t.Fatalf("creating expense: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("closing store: %v", err)
	}

	got, err := openStore(t, path).List(t.Context())
	if err != nil {
		t.Fatalf("listing expenses: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("got %d expenses, want 1", len(got))
	}
}

func TestStoreUpdate(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := openStore(t, filepath.Join(t.TempDir(), "test.db"))

	draft := expense.Draft{AmountMinor: 1250, Category: "Кафе", SpentOn: "2026-12-28", Note: "обед"}
	other, err := store.Create(ctx, draft)
	if err != nil {
		t.Fatalf("creating expense: %v", err)
	}
	target, err := store.Create(ctx, draft)
	if err != nil {
		t.Fatalf("creating expense: %v", err)
	}

	target.Draft = expense.Draft{AmountMinor: 99, Category: "Транспорт", SpentOn: "2026-12-01"}
	if err := store.Update(ctx, target); err != nil {
		t.Fatalf("updating expense: %v", err)
	}
	if err := store.Update(ctx, expense.Expense{ID: target.ID + 1, Draft: draft}); !errors.Is(err, expense.ErrNotFound) {
		t.Errorf("updating missing expense: error = %v, want ErrNotFound", err)
	}

	got, err := store.List(ctx)
	if err != nil {
		t.Fatalf("listing expenses: %v", err)
	}
	if want := []expense.Expense{other, target}; !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
