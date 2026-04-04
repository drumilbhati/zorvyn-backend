package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

// CreateUser inserts a new user and returns the created user (admin only)
func (us *UserStore) CreateUser(ctx context.Context, user *model.User, callerRole string) (*model.User, error) {
	if callerRole != "Admin" {
		return nil, ErrUnauthorized
	}

	if user == nil || user.Username == "" || user.Email == "" || user.PasswordHash == "" {
		return nil, ErrInvalidInput
	}

	if !isValidRole(user.Role) {
		return nil, ErrInvalidRole
	}

	if !isValidStatus(user.Status) {
		return nil, ErrInvalidStatus
	}

	user.UserID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	query := `
		INSERT INTO users (userid, username, email, passwordhash, role, status, createdat, updatedat)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING userid, username, email, passwordhash, role, status, createdat, updatedat
	`

	row := us.db.QueryRowContext(ctx, query,
		user.UserID, user.Username, user.Email, user.PasswordHash,
		user.Role, user.Status, user.CreatedAt, user.UpdatedAt,
	)

	var u model.User
	err := row.Scan(&u.UserID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		// Check for unique constraint violation
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}

	return &u, nil
}

// GetUserByID retrieves a user by ID (Admin can view any user, others can only view themselves)
func (us *UserStore) GetUserByID(ctx context.Context, userID uuid.UUID, callerID uuid.UUID, callerRole string) (*model.User, error) {
	// Admin can view any user, others can only view themselves
	if callerRole != "Admin" && callerID != userID {
		return nil, ErrUnauthorized
	}

	query := `
		SELECT userid, username, email, passwordhash, role, status, createdat, updatedat
		FROM users WHERE userid = $1
	`

	row := us.db.QueryRowContext(ctx, query, userID)

	var u model.User
	err := row.Scan(&u.UserID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}

// GetUserByUsername retrieves a user by username (for login)
func (us *UserStore) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `
		SELECT userid, username, email, passwordhash, role, status, createdat, updatedat
		FROM users WHERE username = $1
	`

	row := us.db.QueryRowContext(ctx, query, username)

	var u model.User
	err := row.Scan(&u.UserID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		// Debug: print the actual error
		fmt.Println("GetUserByUsername error for user:", username, "Error:", err)
		return nil, err
	}

	return &u, nil
}

// ListUsers retrieves all users with pagination (admin only)
func (us *UserStore) ListUsers(ctx context.Context, callerRole string, limit, offset int) ([]*model.User, int, error) {
	if callerRole != "Admin" {
		return nil, 0, ErrUnauthorized
	}

	// Get total count
	countQuery := `SELECT COUNT(*) FROM users`
	var total int
	err := us.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT userid, username, email, passwordhash, role, status, createdat, updatedat
		FROM users
		ORDER BY createdat DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := us.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.UserID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, &u)
	}

	return users, total, rows.Err()
}

// UpdateUser updates user fields (admin only)
func (us *UserStore) UpdateUser(ctx context.Context, userID uuid.UUID, callerRole string, updates map[string]interface{}) (*model.User, error) {
	if callerRole != "Admin" {
		return nil, ErrUnauthorized
	}

	if len(updates) == 0 {
		// Safe to call with empty userID since we're already admin-verified
		return us.GetUserByID(ctx, userID, uuid.Nil, "Admin")
	}

	// Only allow safe fields to be updated
	allowedFields := map[string]bool{
		"username": true,
		"email":    true,
		"role":     true,
		"status":   true,
	}

	for field := range updates {
		if !allowedFields[field] {
			return nil, ErrInvalidInput
		}
	}

	// Validate role and status if being updated
	if role, ok := updates["role"]; ok {
		if !isValidRole(role.(string)) {
			return nil, ErrInvalidRole
		}
	}
	if status, ok := updates["status"]; ok {
		if !isValidStatus(status.(string)) {
			return nil, ErrInvalidStatus
		}
	}

	updates["updatedat"] = time.Now()

	// Build dynamic UPDATE query
	query := `UPDATE users SET `
	args := []interface{}{}
	i := 1

	for field, value := range updates {
		if field == "updatedat" {
			continue
		}
		if len(args) > 0 {
			query += ", "
		}
		query += field + " = $" + fmt.Sprintf("%d", i)
		args = append(args, value)
		i++
	}

	query += ", updatedat = $" + fmt.Sprintf("%d", i) + " WHERE userid = $" + fmt.Sprintf("%d", i+1) + " RETURNING userid, username, email, passwordhash, role, status, createdat, updatedat"
	args = append(args, updates["updatedat"], userID)

	row := us.db.QueryRowContext(ctx, query, args...)

	var u model.User
	err := row.Scan(&u.UserID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}

	return &u, nil
}

// DeleteUser soft deletes a user by setting status to inactive (admin only)
func (us *UserStore) DeleteUser(ctx context.Context, userID uuid.UUID, callerRole string) error {
	if callerRole != "Admin" {
		return ErrUnauthorized
	}

	query := `UPDATE users SET status = $1, updatedat = $2 WHERE userid = $3`

	result, err := us.db.ExecContext(ctx, query, "inactive", time.Now(), userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// Helper functions
func isValidRole(role string) bool {
	return role == "Admin" || role == "Analyst" || role == "Viewer"
}

func isValidStatus(status string) bool {
	return status == "active" || status == "inactive"
}
