package domain

import "errors"

var ErrorNotFound = errors.New("transaction not found")

type Transaction struct {
	ID int64 `json:"id"`
	Amount float64 `json:"amount"`
	Category string `json:"category"`
	Date string `json:"date"`
}

func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	if t.Category == "" {
		return errors.New("category is required")
	}

	if t.Date == "" {
		return errors.New("date is required")
	}
	return nil
}
