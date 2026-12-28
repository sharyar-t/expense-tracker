package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

type fakeStore struct {
	err error
}

func (s fakeStore) List(context.Context) ([]expense.Expense, error) {
	return []expense.Expense{}, s.err
}

func (s fakeStore) Create(_ context.Context, draft expense.Draft) (expense.Expense, error) {
	return expense.Expense{ID: 7, Draft: draft}, s.err
}

func (s fakeStore) Update(context.Context, expense.Expense) error {
	return s.err
}

func (s fakeStore) Delete(context.Context, int64) error {
	return s.err
}

func TestHandler(t *testing.T) {
	t.Parallel()

	const validBody = `{"amountMinor":1250,"category":" Кафе ","spentOn":"2026-12-28","note":"обед"}`

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		fetchSite  string
		storeErr   error
		wantStatus int
		wantBody   string
	}{
		{name: "health", method: http.MethodGet, path: "/api/health", wantStatus: http.StatusOK, wantBody: `{"status":"ok"}`},
		{name: "empty list is an array", method: http.MethodGet, path: "/api/expenses", wantStatus: http.StatusOK, wantBody: `[]`},
		{name: "list hides internal error", method: http.MethodGet, path: "/api/expenses", storeErr: errors.New("secret"), wantStatus: http.StatusInternalServerError, wantBody: `{"error":"internal server error"}`},
		{name: "create", method: http.MethodPost, path: "/api/expenses", body: validBody, wantStatus: http.StatusCreated, wantBody: `{"id":7,"amountMinor":1250,"category":"Кафе","spentOn":"2026-12-28","note":"обед"}`},
		{name: "create rejects invalid expense", method: http.MethodPost, path: "/api/expenses", body: `{"amountMinor":0}`, wantStatus: http.StatusBadRequest, wantBody: "amountMinor"},
		{name: "create rejects fractional amount", method: http.MethodPost, path: "/api/expenses", body: `{"amountMinor":12.5}`, wantStatus: http.StatusBadRequest, wantBody: "valid expense"},
		{name: "create rejects trailing data", method: http.MethodPost, path: "/api/expenses", body: validBody + `{}`, wantStatus: http.StatusBadRequest, wantBody: "single JSON object"},
		{name: "create rejects large body", method: http.MethodPost, path: "/api/expenses", body: `{"note":"` + strings.Repeat("a", maxBodyBytes) + `"}`, wantStatus: http.StatusRequestEntityTooLarge, wantBody: "too large"},
		{name: "create rejects other sites", method: http.MethodPost, path: "/api/expenses", body: validBody, fetchSite: "cross-site", wantStatus: http.StatusForbidden},
		{name: "update", method: http.MethodPut, path: "/api/expenses/9", body: validBody, wantStatus: http.StatusOK, wantBody: `{"id":9,"amountMinor":1250,"category":"Кафе","spentOn":"2026-12-28","note":"обед"}`},
		{name: "update rejects invalid expense", method: http.MethodPut, path: "/api/expenses/9", body: `{"amountMinor":0}`, wantStatus: http.StatusBadRequest, wantBody: "amountMinor"},
		{name: "update missing", method: http.MethodPut, path: "/api/expenses/9", body: validBody, storeErr: expense.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: "not found"},
		{name: "update bad id", method: http.MethodPut, path: "/api/expenses/abc", body: validBody, wantStatus: http.StatusBadRequest, wantBody: "integer"},
		{name: "delete", method: http.MethodDelete, path: "/api/expenses/7", wantStatus: http.StatusNoContent},
		{name: "delete missing", method: http.MethodDelete, path: "/api/expenses/7", storeErr: expense.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: "not found"},
		{name: "delete bad id", method: http.MethodDelete, path: "/api/expenses/abc", wantStatus: http.StatusBadRequest, wantBody: "integer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tt.fetchSite)
			}
			rec := httptest.NewRecorder()
			NewHandler(slog.New(slog.DiscardHandler), fakeStore{err: tt.storeErr}).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); !strings.Contains(got, tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", got, tt.wantBody)
			}
		})
	}
}
