package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/google/uuid"
)

type TransactionStore struct {
	db *sql.DB
}

func NewTransactionStore(db *sql.DB) *TransactionStore {
	return &TransactionStore{db: db}
}

// CreateTransaction inserts a new transaction
func (ts *TransactionStore) CreateTransaction(ctx context.Context, txn *model.Transaction) (*model.Transaction, error) {
	if txn == nil || txn.UserID == uuid.Nil || txn.Amount == 0 {
		return nil, ErrInvalidInput
	}

	if !isValidTransactionType(txn.Type) {
		return nil, ErrInvalidTransactionType
	}

	if txn.Amount < 0 {
		return nil, ErrInvalidAmount
	}

	txn.TransactionID = uuid.New()
	txn.CreatedAt = time.Now()
	txn.UpdatedAt = time.Now()

	query := `
		INSERT INTO transactions (transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
	`

	row := ts.db.QueryRowContext(ctx, query,
		txn.TransactionID, txn.UserID, txn.Amount, txn.Currency, txn.Type, txn.CategoryID, txn.TransactionDate, txn.Description, txn.CreatedAt, txn.UpdatedAt,
	)

	var t model.Transaction
	err := row.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

// GetTransactionByID retrieves a transaction by ID
func (ts *TransactionStore) GetTransactionByID(ctx context.Context, transactionID uuid.UUID) (*model.Transaction, error) {
	query := `
		SELECT transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
		FROM transactions WHERE transactionId = $1
	`

	row := ts.db.QueryRowContext(ctx, query, transactionID)

	var t model.Transaction
	err := row.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTransactionNotFound
		}
		return nil, err
	}

	return &t, nil
}

// ListUserTransactions retrieves all transactions for a user with pagination
func (ts *TransactionStore) ListUserTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*model.Transaction, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM transactions WHERE userId = $1`
	var total int
	err := ts.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
		FROM transactions WHERE userId = $1
		ORDER BY transactionDate DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := ts.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, &t)
	}

	return transactions, total, rows.Err()
}

// ListUserTransactionsByType retrieves transactions filtered by type with pagination
func (ts *TransactionStore) ListUserTransactionsByType(ctx context.Context, userID uuid.UUID, txnType string, limit, offset int) ([]*model.Transaction, int, error) {
	if !isValidTransactionType(txnType) {
		return nil, 0, ErrInvalidTransactionType
	}

	// Get total count
	countQuery := `SELECT COUNT(*) FROM transactions WHERE userId = $1 AND transactionType = $2`
	var total int
	err := ts.db.QueryRowContext(ctx, countQuery, userID, txnType).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
		FROM transactions WHERE userId = $1 AND transactionType = $2
		ORDER BY transactionDate DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := ts.db.QueryContext(ctx, query, userID, txnType, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, &t)
	}

	return transactions, total, rows.Err()
}

// ListUserTransactionsByCategory retrieves transactions filtered by category with pagination
func (ts *TransactionStore) ListUserTransactionsByCategory(ctx context.Context, userID uuid.UUID, categoryID uuid.UUID, limit, offset int) ([]*model.Transaction, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM transactions WHERE userId = $1 AND categoryId = $2`
	var total int
	err := ts.db.QueryRowContext(ctx, countQuery, userID, categoryID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
		FROM transactions WHERE userId = $1 AND categoryId = $2
		ORDER BY transactionDate DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := ts.db.QueryContext(ctx, query, userID, categoryID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, &t)
	}

	return transactions, total, rows.Err()
}

// ListUserTransactionsByDateRange retrieves transactions within a date range with pagination
func (ts *TransactionStore) ListUserTransactionsByDateRange(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*model.Transaction, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM transactions WHERE userId = $1 AND transactionDate >= $2 AND transactionDate <= $3`
	var total int
	err := ts.db.QueryRowContext(ctx, countQuery, userID, startDate, endDate).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
		FROM transactions WHERE userId = $1 AND transactionDate >= $2 AND transactionDate <= $3
		ORDER BY transactionDate DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := ts.db.QueryContext(ctx, query, userID, startDate, endDate, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []*model.Transaction
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, &t)
	}

	return transactions, total, rows.Err()
}

// UpdateTransaction updates transaction fields
func (ts *TransactionStore) UpdateTransaction(ctx context.Context, transactionID uuid.UUID, amount *float64, description *string, categoryID *uuid.UUID) (*model.Transaction, error) {
	if amount != nil && *amount < 0 {
		return nil, ErrInvalidAmount
	}

	// Get current transaction first
	current, err := ts.GetTransactionByID(ctx, transactionID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if amount != nil {
		current.Amount = *amount
	}
	if description != nil {
		current.Description = description
	}
	if categoryID != nil {
		current.CategoryID = categoryID
	}
	current.UpdatedAt = time.Now()

	query := `
		UPDATE transactions 
		SET amount = $1, description = $2, categoryId = $3, updatedAt = $4
		WHERE transactionId = $5
		RETURNING transactionId, userId, amount, currency, transactionType, categoryId, transactionDate, description, createdAt, updatedAt
	`

	row := ts.db.QueryRowContext(ctx, query, current.Amount, current.Description, current.CategoryID, current.UpdatedAt, transactionID)

	var t model.Transaction
	err = row.Scan(&t.TransactionID, &t.UserID, &t.Amount, &t.Currency, &t.Type, &t.CategoryID, &t.TransactionDate, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTransactionNotFound
		}
		return nil, err
	}

	return &t, nil
}

// DeleteTransaction deletes a transaction
func (ts *TransactionStore) DeleteTransaction(ctx context.Context, transactionID uuid.UUID) error {
	query := `DELETE FROM transactions WHERE transactionId = $1`

	result, err := ts.db.ExecContext(ctx, query, transactionID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

// Helper function
func isValidTransactionType(txnType string) bool {
	return txnType == "Income" || txnType == "Expense"
}
