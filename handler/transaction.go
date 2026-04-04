package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type TransactionHandler struct {
	transactionStore *store.TransactionStore
	categoryStore    *store.CategoryStore
}

func NewTransactionHandler(transactionStore *store.TransactionStore, categoryStore *store.CategoryStore) *TransactionHandler {
	return &TransactionHandler{
		transactionStore: transactionStore,
		categoryStore:    categoryStore,
	}
}

type CreateTransactionRequest struct {
	Amount          float64    `json:"amount"`
	Currency        string     `json:"currency"`
	Type            string     `json:"type"`
	CategoryID      *uuid.UUID `json:"categoryId,omitempty"`
	TransactionDate time.Time  `json:"transactionDate"`
	Description     *string    `json:"description,omitempty"`
}

type UpdateTransactionRequest struct {
	Amount      *float64   `json:"amount,omitempty"`
	CategoryID  *uuid.UUID `json:"categoryId,omitempty"`
	Description *string    `json:"description,omitempty"`
}

// CreateTransaction creates a new transaction (Analyst/Admin only)
func (th *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Only Admin can create transactions
	if auth.Role != "Admin" {
		ErrorResponse(w, http.StatusForbidden, "admin access required to create transactions")
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Amount == 0 || req.Currency == "" || req.Type == "" {
		ErrorResponse(w, http.StatusBadRequest, "amount, currency, and type required")
		return
	}

	if req.Amount < 0 {
		ErrorResponse(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	txn := &model.Transaction{
		UserID:          auth.UserID,
		Amount:          req.Amount,
		Currency:        req.Currency,
		Type:            req.Type,
		CategoryID:      req.CategoryID,
		TransactionDate: req.TransactionDate,
		Description:     req.Description,
	}

	created, err := th.transactionStore.CreateTransaction(ctx, txn)
	if err != nil {
		if err == store.ErrInvalidTransactionType {
			ErrorResponse(w, http.StatusBadRequest, "invalid transaction type")
		} else if err == store.ErrInvalidAmount {
			ErrorResponse(w, http.StatusBadRequest, "invalid amount")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to create transaction")
		}
		return
	}

	SuccessResponse(w, http.StatusCreated, "transaction created", map[string]interface{}{
		"transactionId":   created.TransactionID.String(),
		"userId":          created.UserID.String(),
		"amount":          created.Amount,
		"currency":        created.Currency,
		"type":            created.Type,
		"categoryId":      created.CategoryID,
		"transactionDate": created.TransactionDate,
		"description":     created.Description,
		"createdAt":       created.CreatedAt,
	})
}

// GetTransaction retrieves a transaction (owner or admin)
func (th *TransactionHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Viewers cannot access transaction data
	if auth.Role == "Viewer" {
		ErrorResponse(w, http.StatusForbidden, "viewers cannot access transaction data")
		return
	}

	txnIDStr := mux.Vars(r)["id"]
	txnID, err := uuid.Parse(txnIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid transaction ID")
		return
	}

	txn, err := th.transactionStore.GetTransactionByID(ctx, txnID)
	if err != nil {
		if err == store.ErrTransactionNotFound {
			ErrorResponse(w, http.StatusNotFound, "transaction not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	// Analysts and Admins can view all transactions
	// (Viewers already blocked above)

	SuccessResponse(w, http.StatusOK, "transaction retrieved", map[string]interface{}{
		"transactionId":   txn.TransactionID.String(),
		"userId":          txn.UserID.String(),
		"amount":          txn.Amount,
		"currency":        txn.Currency,
		"type":            txn.Type,
		"categoryId":      txn.CategoryID,
		"transactionDate": txn.TransactionDate,
		"description":     txn.Description,
		"createdAt":       txn.CreatedAt,
		"updatedAt":       txn.UpdatedAt,
	})
}

// ListUserTransactions lists all transactions for a user with pagination (analyst/admin)
func (th *TransactionHandler) ListUserTransactions(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Viewers cannot access transaction data
	if auth.Role == "Viewer" {
		ErrorResponse(w, http.StatusForbidden, "viewers cannot access transaction data")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Analysts and Admins can view all users' transactions

	// Parse pagination params
	limit := 10
	offset := 0
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	txns, total, err := th.transactionStore.ListUserTransactions(ctx, userID, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "database error")
		return
	}

	var response []map[string]interface{}
	for _, t := range txns {
		response = append(response, map[string]interface{}{
			"transactionId":   t.TransactionID.String(),
			"userId":          t.UserID.String(),
			"amount":          t.Amount,
			"currency":        t.Currency,
			"type":            t.Type,
			"categoryId":      t.CategoryID,
			"transactionDate": t.TransactionDate,
			"description":     t.Description,
			"createdAt":       t.CreatedAt,
			"updatedAt":       t.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "transactions retrieved", NewPaginatedResponse(response, total, limit, offset))
}

// ListUserTransactionsByType filters transactions by type with pagination (analyst/admin)
func (th *TransactionHandler) ListUserTransactionsByType(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Viewers cannot access transaction data
	if auth.Role == "Viewer" {
		ErrorResponse(w, http.StatusForbidden, "viewers cannot access transaction data")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Analysts and Admins can view all users' transactions

	txnType := mux.Vars(r)["type"]

	// Parse pagination params
	limit := 10
	offset := 0
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	txns, total, err := th.transactionStore.ListUserTransactionsByType(ctx, userID, txnType, limit, offset)
	if err != nil {
		if err == store.ErrInvalidTransactionType {
			ErrorResponse(w, http.StatusBadRequest, "invalid transaction type")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	var response []map[string]interface{}
	for _, t := range txns {
		response = append(response, map[string]interface{}{
			"transactionId":   t.TransactionID.String(),
			"userId":          t.UserID.String(),
			"amount":          t.Amount,
			"currency":        t.Currency,
			"type":            t.Type,
			"categoryId":      t.CategoryID,
			"transactionDate": t.TransactionDate,
			"description":     t.Description,
			"createdAt":       t.CreatedAt,
			"updatedAt":       t.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "transactions retrieved", NewPaginatedResponse(response, total, limit, offset))
}

// ListUserTransactionsByCategory filters transactions by category with pagination (analyst/admin)
func (th *TransactionHandler) ListUserTransactionsByCategory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Viewers cannot access transaction data
	if auth.Role == "Viewer" {
		ErrorResponse(w, http.StatusForbidden, "viewers cannot access transaction data")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Analysts and Admins can view all users' transactions

	categoryIDStr := mux.Vars(r)["categoryId"]
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	// Parse pagination params
	limit := 10
	offset := 0
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	txns, total, err := th.transactionStore.ListUserTransactionsByCategory(ctx, userID, categoryID, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "database error")
		return
	}

	var response []map[string]interface{}
	for _, t := range txns {
		response = append(response, map[string]interface{}{
			"transactionId":   t.TransactionID.String(),
			"userId":          t.UserID.String(),
			"amount":          t.Amount,
			"currency":        t.Currency,
			"type":            t.Type,
			"categoryId":      t.CategoryID,
			"transactionDate": t.TransactionDate,
			"description":     t.Description,
			"createdAt":       t.CreatedAt,
			"updatedAt":       t.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "transactions retrieved", NewPaginatedResponse(response, total, limit, offset))
}

// ListUserTransactionsByDateRange filters transactions by date range with pagination (analyst/admin)
func (th *TransactionHandler) ListUserTransactionsByDateRange(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Viewers cannot access transaction data
	if auth.Role == "Viewer" {
		ErrorResponse(w, http.StatusForbidden, "viewers cannot access transaction data")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Analysts and Admins can view all users' transactions

	startDateStr := r.URL.Query().Get("startDate")
	endDateStr := r.URL.Query().Get("endDate")

	if startDateStr == "" || endDateStr == "" {
		ErrorResponse(w, http.StatusBadRequest, "startDate and endDate query parameters required")
		return
	}

	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid startDate format (use RFC3339)")
		return
	}

	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid endDate format (use RFC3339)")
		return
	}

	// Parse pagination params
	limit := 10
	offset := 0
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	txns, total, err := th.transactionStore.ListUserTransactionsByDateRange(ctx, userID, startDate, endDate, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "database error")
		return
	}

	var response []map[string]interface{}
	for _, t := range txns {
		response = append(response, map[string]interface{}{
			"transactionId":   t.TransactionID.String(),
			"userId":          t.UserID.String(),
			"amount":          t.Amount,
			"currency":        t.Currency,
			"type":            t.Type,
			"categoryId":      t.CategoryID,
			"transactionDate": t.TransactionDate,
			"description":     t.Description,
			"createdAt":       t.CreatedAt,
			"updatedAt":       t.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "transactions retrieved", NewPaginatedResponse(response, total, limit, offset))
}

// UpdateTransaction updates a transaction (owner/analyst or admin)
func (th *TransactionHandler) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	txnIDStr := mux.Vars(r)["id"]
	txnID, err := uuid.Parse(txnIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid transaction ID")
		return
	}

	// Get transaction to check ownership
	txn, err := th.transactionStore.GetTransactionByID(ctx, txnID)
	if err != nil {
		if err == store.ErrTransactionNotFound {
			ErrorResponse(w, http.StatusNotFound, "transaction not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	// Check access: owner (analyst) or admin
	if auth.Role != "Admin" && auth.UserID != txn.UserID {
		ErrorResponse(w, http.StatusForbidden, "cannot modify other users' transactions")
		return
	}

	var req UpdateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Amount != nil && *req.Amount < 0 {
		ErrorResponse(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	updated, err := th.transactionStore.UpdateTransaction(ctx, txnID, req.Amount, req.Description, req.CategoryID)
	if err != nil {
		if err == store.ErrTransactionNotFound {
			ErrorResponse(w, http.StatusNotFound, "transaction not found")
		} else if err == store.ErrInvalidAmount {
			ErrorResponse(w, http.StatusBadRequest, "invalid amount")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to update transaction")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "transaction updated", map[string]interface{}{
		"transactionId":   updated.TransactionID.String(),
		"userId":          updated.UserID.String(),
		"amount":          updated.Amount,
		"currency":        updated.Currency,
		"type":            updated.Type,
		"categoryId":      updated.CategoryID,
		"transactionDate": updated.TransactionDate,
		"description":     updated.Description,
		"createdAt":       updated.CreatedAt,
		"updatedAt":       updated.UpdatedAt,
	})
}

// DeleteTransaction deletes a transaction (owner/analyst or admin)
func (th *TransactionHandler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	txnIDStr := mux.Vars(r)["id"]
	txnID, err := uuid.Parse(txnIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid transaction ID")
		return
	}

	// Get transaction to check ownership
	txn, err := th.transactionStore.GetTransactionByID(ctx, txnID)
	if err != nil {
		if err == store.ErrTransactionNotFound {
			ErrorResponse(w, http.StatusNotFound, "transaction not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	// Check access: owner (analyst) or admin
	if auth.Role != "Admin" && auth.UserID != txn.UserID {
		ErrorResponse(w, http.StatusForbidden, "cannot delete other users' transactions")
		return
	}

	err = th.transactionStore.DeleteTransaction(ctx, txnID)
	if err != nil {
		if err == store.ErrTransactionNotFound {
			ErrorResponse(w, http.StatusNotFound, "transaction not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to delete transaction")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "transaction deleted", nil)
}
