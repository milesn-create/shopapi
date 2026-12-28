package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/go-chi/chi/v5"
	"github.com/milesn-create/shopapi/internal/repository"
	"github.com/milesn-create/shopapi/internal/service"
)

type SupplierHandler struct {
	serv service.SupplierService
}

func NewSupplierHandler(serv service.SupplierService) *SupplierHandler {
	return &SupplierHandler{serv: serv}
}
func (h *SupplierHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	suppliers, err := h.serv.GetAll(r.Context())
	if err != nil {
		slog.Error("get all suppliers", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(suppliers)
	if err != nil {
		slog.Error("get all suppliers", "error", err)
	}
}
func (h *SupplierHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	supplier, err := h.serv.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "supplier not found", http.StatusNotFound)
			return
		}
		slog.Error("get supplier by id", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(supplier)
	if err != nil {
		slog.Error("get supplier by id", "error", err)
	}
}
