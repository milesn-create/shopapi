package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
	"github.com/milesn-create/shopapi/internal/service"
)

type ClientHandler struct {
	serv     service.ClientService
	validate *validator.Validate
}

func NewClientHandler(serv service.ClientService) *ClientHandler {
	return &ClientHandler{serv: serv, validate: validator.New(validator.WithRequiredStructEnabled())}
}
func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto model.ClientDTO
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
	client, err := h.serv.Create(r.Context(), dto)
	if err != nil {
		slog.Error("create client", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, client)
}
func (h *ClientHandler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	err = h.serv.DeleteByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "client not found", http.StatusNotFound)
			return
		}
		slog.Error("delete client by id", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *ClientHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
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
			http.Error(w, "client not found", http.StatusNotFound)
			return
		}
		slog.Error("update client address", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *ClientHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	var limit *int
	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		limInt, err := strconv.Atoi(limitStr)
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = &limInt
	}
	var offset *int
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr != "" {
		offsetInt, err := strconv.Atoi(offsetStr)
		if err != nil {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = &offsetInt
	}
	clients, err := h.serv.GetAll(r.Context(), limit, offset)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPagination) {
			http.Error(w, "invalid pagination", http.StatusBadRequest)
			return
		}
		slog.Error("get all clients", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, clients)
}
func (h *ClientHandler) GetByNameAndSurname(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	surname := r.URL.Query().Get("surname")
	if name == "" || surname == "" {
		http.Error(w, "name or surname is empty", http.StatusBadRequest)
		return
	}
	clients, err := h.serv.GetByNameAndSurname(r.Context(), name, surname)
	if err != nil {
		slog.Error("get clients by name and surname", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, clients)
}
