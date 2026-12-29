package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/mapper"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
	"github.com/milesn-create/shopapi/internal/service"
)

type ProductHandler struct {
	serv     service.ProductService
	validate *validator.Validate
}

func NewProductHandler(serv service.ProductService) *ProductHandler {
	return &ProductHandler{serv: serv, validate: validator.New(validator.WithRequiredStructEnabled())}
}
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto model.ProductDTO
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
	product, err := h.serv.Create(r.Context(), dto)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrInvalidReference):
			http.Error(w, "invalid reference", http.StatusBadRequest)
		case errors.Is(err, service.ErrNegativePrice):
			http.Error(w, "negative price", http.StatusBadRequest)
		case errors.Is(err, mapper.ErrIncorrectID):
			http.Error(w, "invalid id (suppliers or images)", http.StatusBadRequest)
		default:
			slog.Error("create product", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusCreated, product)
}
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	product, err := h.serv.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}
		slog.Error("get product by id", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, product)
}
func (h *ProductHandler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	err = h.serv.DeleteByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}
		slog.Error("delete product by id", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *ProductHandler) DecreaseStock(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var amount model.AmountDTO
	err = json.NewDecoder(r.Body).Decode(&amount)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	err = h.validate.Struct(amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.serv.DecreaseStock(r.Context(), id, amount.Amount)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAmount):
			http.Error(w, "invalid amount", http.StatusBadRequest)
		case errors.Is(err, repository.ErrInsufficientStock):
			http.Error(w, "insufficient stock", http.StatusConflict)
		case errors.Is(err, repository.ErrNotFound):
			http.Error(w, "product not found", http.StatusNotFound)
		default:
			slog.Error("decrease stock", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *ProductHandler) GetAvailable(w http.ResponseWriter, r *http.Request) {
	products, err := h.serv.GetAvailable(r.Context())
	if err != nil {
		slog.Error("get available products", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, products)
}
