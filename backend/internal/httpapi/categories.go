package httpapi

import (
	"net/http"

	"github.com/sharyar-t/expense-tracker/backend/internal/expense"
)

type categoryRequest struct {
	Name string `json:"name"`
}

func (h *handler) listCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.store.ListCategories(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusOK, categories)
}

func (h *handler) createCategory(w http.ResponseWriter, r *http.Request) {
	name, ok := h.readCategoryName(w, r)
	if !ok {
		return
	}

	created, err := h.store.CreateCategory(r.Context(), name)
	if err != nil {
		h.storeError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, created)
}

func (h *handler) renameCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := h.readID(w, r)
	if !ok {
		return
	}
	name, ok := h.readCategoryName(w, r)
	if !ok {
		return
	}

	renamed := expense.Category{ID: id, Name: name}
	if err := h.store.RenameCategory(r.Context(), renamed); err != nil {
		h.storeError(w, r, err)
		return
	}
	h.writeJSON(w, http.StatusOK, renamed)
}

func (h *handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := h.readID(w, r)
	if !ok {
		return
	}

	if err := h.store.DeleteCategory(r.Context(), id); err != nil {
		h.storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readCategoryName читает и проверяет название категории.
// При ошибке сам отправляет ответ и возвращает false.
func (h *handler) readCategoryName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var request categoryRequest
	if !h.readJSON(w, r, &request) {
		return "", false
	}
	name, err := expense.NormalizeCategoryName(request.Name)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return "", false
	}
	return name, true
}
