package handler

import (
	"encoding/csv"
	"net/http"

	"yourapp/internal/service"
)

type ExportHandler struct {
	exportService service.ExportService
}

func NewExportHandler(s service.ExportService) *ExportHandler {
	return &ExportHandler{exportService: s}
}

func (h *ExportHandler) ExportOrders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="orders.csv"`)

	cw := csv.NewWriter(w)
	defer cw.Flush()

	if err := h.exportService.ExportOrdersCSV(ctx, *cw); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
