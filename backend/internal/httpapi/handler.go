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

// Store — хранилище, которое нужно обработчикам.
type Store interface {
	List(ctx context.Context) ([]expense.Expense, error)
	Create(ctx context.Context, draft expense.Draft) (expense.Expense, error)
	Update(ctx context.Context, e expense.Expense) error
	Delete(ctx context.Context, id int64) error

	ListCategories(ctx context.Context) ([]expense.Category, error)
	CreateCategory(ctx context.Context, name string) (expense.Category, error)
	RenameCategory(ctx context.Context, category expense.Category) error
	DeleteCategory(ctx context.Context, id int64) error
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type handler struct {
	logger *slog.Logger
	store  Store
}

// NewHandler собирает маршруты API.
func NewHandler(logger *slog.Logger, store Store) http.Handler {
	h := &handler{logger: logger, store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/expenses", h.listExpenses)
	mux.HandleFunc("POST /api/expenses", h.createExpense)
	mux.HandleFunc("PUT /api/expenses/{id}", h.updateExpense)
	mux.HandleFunc("DELETE /api/expenses/{id}", h.deleteExpense)
	mux.HandleFunc("GET /api/categories", h.listCategories)
	mux.HandleFunc("POST /api/categories", h.createCategory)
	mux.HandleFunc("PUT /api/categories/{id}", h.renameCategory)
	mux.HandleFunc("DELETE /api/categories/{id}", h.deleteCategory)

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
	draft, ok := h.readDraft(w, r)
	if !ok {
		return
	}

	created, err := h.store.Create(r.Context(), draft)
	if err != nil {
		h.storeError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, created)
}

func (h *handler) updateExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := h.readID(w, r)
	if !ok {
		return
	}
	draft, ok := h.readDraft(w, r)
	if !ok {
		return
	}

	updated := expense.Expense{ID: id, Draft: draft}
	if err := h.store.Update(r.Context(), updated); err != nil {
		h.storeError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusOK, updated)
}

func (h *handler) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := h.readID(w, r)
	if !ok {
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		h.storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readID читает ID из пути. При ошибке сам отправляет ответ и возвращает false.
func (h *handler) readID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "id must be an integer")
		return 0, false
	}
	return id, true
}

// readDraft читает и проверяет расход из тела запроса.
// При ошибке сам отправляет ответ и возвращает false.
func (h *handler) readDraft(w http.ResponseWriter, r *http.Request) (expense.Draft, bool) {
	var draft expense.Draft
	if !h.readJSON(w, r, &draft) {
		return expense.Draft{}, false
	}
	draft, err := draft.Normalize()
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return expense.Draft{}, false
	}
	return draft, true
}

// readJSON разбирает тело запроса в target.
// При ошибке сам отправляет ответ и возвращает false.
func (h *handler) readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			h.writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return false
		}
		h.writeError(w, http.StatusBadRequest, "request body must be valid JSON with known fields")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		h.writeError(w, http.StatusBadRequest, "request body must contain a single JSON object")
		return false
	}
	return true
}

// storeError переводит ошибки предметной области в ответы 4xx, а остальные — в 500.
func (h *handler) storeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, expense.ErrInvalid):
		h.writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, expense.ErrNotFound), errors.Is(err, expense.ErrCategoryNotFound):
		h.writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, expense.ErrCategoryExists), errors.Is(err, expense.ErrCategoryInUse):
		h.writeError(w, http.StatusConflict, err.Error())
	default:
		h.internalError(w, r, err)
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
