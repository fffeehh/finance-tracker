package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/fffeehh/finance-tracker/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionService struct {
pool *pgxpool.Pool
}

func NewTransactionService(pool *pgxpool.Pool) *TransactionService {
	return &TransactionService{
		pool: pool,
	}
}

func (s *TransactionService) Save(t domain.Transaction) (domain.Transaction, error) {
	query := `
	INSERT INTO transactions (amount, category, date)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	err := s.pool.QueryRow(context.Background(), query, t.Amount, t.Category, t.Date).Scan(&t.ID)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("failed to insert transaction: %w", err) 
	}
	return t, nil
}

func (s *TransactionService) GetByID(id int64) (domain.Transaction, error) {
	query := `
	SELECT id, amount, category, date FROM transactions
	WHERE id = $1
	`

	var t domain.Transaction
	err := s.pool.QueryRow(context.Background(), query, id).Scan(&t.ID, &t.Amount, &t.Category, &t.Date)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows){
			return domain.Transaction{}, domain.ErrorNotFound
		}
		return domain.Transaction{}, fmt.Errorf("db error: %w", err)
	}
	return t, nil
}
