package model

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	TransactionID   uuid.UUID  `json:"transactionId"`
	UserID          uuid.UUID  `json:"userId"`
	Amount          float64    `json:"amount"`
	Currency        string     `json:"currency"`
	Type            string     `json:"type"`
	CategoryID      *uuid.UUID `json:"categoryId"`
	TransactionDate time.Time  `json:"transactionDate"`
	Description     *string    `json:"description"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
