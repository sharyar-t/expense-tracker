// Package httpapi содержит маршруты и обработчики HTTP API.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

const maxBodyBytes = 64 << 10

// ExpenseStore — хранилище расходов, которое нужно обработчикам.
type ExpenseStore interface {
	List(ctx context.Context) ([]expense.Expense, error)
	Create(ctx context.Context, draft expense.Draft) (expense.Expense, error)
	Delete(ctx context.Context, id int64) error
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type handler struct {
	logger *slog.Logger
	store  ExpenseStore
}

// NewHandler собирает маршруты API.
func NewHandler(logger *slog.Logger, store ExpenseStore) http.Handler {
	h := &handler{logger: logger, store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/expenses", h.listExpenses)
	mux.HandleFunc("POST /api/expenses", h.createExpense)
	mux.HandleFunc("DELETE /api/expenses/{id}", h.deleteExpense)

	// Не даёт чужим сайтам менять данные через браузер пользователя.
	return http.NewCrossOriginProtection().Handler(mux)
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	h.writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *handler) listExpenses(w http.ResponseWriter, r *http.Request) {
	expenses, err := h.store.List(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusOK, expenses)
}

func (h *handler) createExpense(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	var draft expense.Draft
	if err := decoder.Decode(&draft); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			h.writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		h.writeError(w, http.StatusBadRequest, "request body must be a valid expense in JSON")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		h.writeError(w, http.StatusBadRequest, "request body must contain a single JSON object")
		return
	}

	draft, err := draft.Normalize()
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.store.Create(r.Context(), draft)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, created)
}

func (h *handler) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "expense id must be an integer")
		return
	}

	switch err := h.store.Delete(r.Context(), id); {
	case errors.Is(err, expense.ErrNotFound):
		h.writeError(w, http.StatusNotFound, "expense not found")
	case err != nil:
		h.internalError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// internalError пишет подробности в лог, а клиенту отдаёт общий текст.
func (h *handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	h.writeError(w, http.StatusInternalServerError, "internal server error")
}

func (h *handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, errorResponse{Error: message})
}

func (h *handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.logger.Error("writing response", "error", err)
	}
}
