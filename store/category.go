package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/google/uuid"
)

type CategoryStore struct {
	db *sql.DB
}

func NewCategoryStore(db *sql.DB) *CategoryStore {
	return &CategoryStore{db: db}
}

// CreateCategory inserts a new category (admin only)
func (cs *CategoryStore) CreateCategory(ctx context.Context, category *model.Category, callerRole string) (*model.Category, error) {
	if callerRole != "Admin" {
		return nil, ErrUnauthorized
	}

	if category == nil || category.Name == "" {
		return nil, ErrInvalidInput
	}

	category.CategoryID = uuid.New()
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()

	query := `
		INSERT INTO categories (categoryid, name, createdat, updatedat)
		VALUES ($1, $2, $3, $4)
		RETURNING categoryid, name, createdat, updatedat
	`

	row := cs.db.QueryRowContext(ctx, query, category.CategoryID, category.Name, category.CreatedAt, category.UpdatedAt)

	var c model.Category
	err := row.Scan(&c.CategoryID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// GetCategoryByID retrieves a category by ID
func (cs *CategoryStore) GetCategoryByID(ctx context.Context, categoryID uuid.UUID) (*model.Category, error) {
	query := `
		SELECT categoryid, name, createdat, updatedat
		FROM categories WHERE categoryid = $1
	`

	row := cs.db.QueryRowContext(ctx, query, categoryID)

	var c model.Category
	err := row.Scan(&c.CategoryID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	return &c, nil
}

// ListCategories retrieves all categories
func (cs *CategoryStore) ListCategories(ctx context.Context) ([]*model.Category, error) {
	query := `
		SELECT categoryid, name, createdat, updatedat
		FROM categories
		ORDER BY createdat DESC
	`

	rows, err := cs.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*model.Category
	for rows.Next() {
		var c model.Category
		err := rows.Scan(&c.CategoryID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}

	return categories, rows.Err()
}

// DeleteCategory deletes a category (admin only)
func (cs *CategoryStore) DeleteCategory(ctx context.Context, categoryID uuid.UUID, callerRole string) error {
	if callerRole != "Admin" {
		return ErrUnauthorized
	}

	query := `DELETE FROM categories WHERE categoryid = $1`

	result, err := cs.db.ExecContext(ctx, query, categoryID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrCategoryNotFound
	}

	return nil
}
