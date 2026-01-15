package repository

import (
	"context"
	"database/sql"
)

type OrderRow struct {
	ID     int64
	Name   string
	Amount float64
}

type OrderRepository interface {
	StreamAll(ctx context.Context, fn func(OrderRow) error) error
}

type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) StreamAll(
	ctx context.Context,
	fn func(OrderRow) error,
) error {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, amount
		FROM orders
		ORDER BY id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var row OrderRow
		if err := rows.Scan(&row.ID, &row.Name, &row.Amount); err != nil {
			return err
		}

		if err := fn(row); err != nil {
			return err
		}
	}

	return rows.Err()
}
