package service

import (
	"context"
	"encoding/csv"
	"strconv"

	"yourapp/internal/repository"
)

type ExportService interface {
	ExportOrdersCSV(ctx context.Context, w csv.Writer) error
}

type exportService struct {
	repo repository.OrderRepository
}

func NewExportService(repo repository.OrderRepository) ExportService {
	return &exportService{repo: repo}
}

func (s *exportService) ExportOrdersCSV(
	ctx context.Context,
	w csv.Writer,
) error {

	// CSV header
	if err := w.Write([]string{"id", "name", "amount"}); err != nil {
		return err
	}

	return s.repo.StreamAll(ctx, func(o repository.OrderRow) error {
		return w.Write([]string{
			strconv.FormatInt(o.ID, 10),
			o.Name,
			strconv.FormatFloat(o.Amount, 'f', 2, 64),
		})
	})
}
