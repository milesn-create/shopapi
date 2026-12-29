package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/go-chi/chi/v5"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
	"github.com/milesn-create/shopapi/internal/service"
)

type SupplierHandler struct {
	serv     service.SupplierService
	validate *validator.Validate
}

func NewSupplierHandler(serv service.SupplierService) *SupplierHandler {
	return &SupplierHandler{serv: serv, validate: validator.New(validator.WithRequiredStructEnabled())}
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
func (h *SupplierHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto model.SupplierDTO
	err := json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	err = h.validate.Struct(dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	supplier, err := h.serv.Create(r.Context(), dto)
	if err != nil {
		slog.Error("create supplier", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(supplier)
	if err != nil {
		slog.Error("create supplier", "error", err)
	}
}
func (h *SupplierHandler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	err = h.serv.DeleteByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "supplier not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, repository.ErrInUse) {
			http.Error(w, "supplier in use", http.StatusConflict)
			return
		}
		slog.Error("delete supplier by id", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *SupplierHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var dto model.AddressDTO
	err = json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	err = h.validate.Struct(dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.serv.UpdateAddress(r.Context(), id, dto)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "supplier not found", http.StatusNotFound)
			return
		}
		slog.Error("update address", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
