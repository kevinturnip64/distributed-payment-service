package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository struct {
	DB *pgxpool.Pool
}

func NewPaymentRepository(db *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{DB: db}
}

func (r *PaymentRepository) Create(ctx context.Context, id string, amount float64) error {
	_, err := r.DB.Exec(ctx,
		`INSERT INTO payments (id, amount, status) VALUES ($1, $2, 'PENDING')`,
		id, amount)
	return err
}

func (r *PaymentRepository) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.DB.Exec(ctx,
		`UPDATE payments SET status=$1 WHERE id=$2`,
		status, id)
	return err
}
