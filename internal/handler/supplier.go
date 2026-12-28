package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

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
