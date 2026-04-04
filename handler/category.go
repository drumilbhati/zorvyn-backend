package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type CategoryHandler struct {
	categoryStore *store.CategoryStore
}

func NewCategoryHandler(categoryStore *store.CategoryStore) *CategoryHandler {
	return &CategoryHandler{categoryStore: categoryStore}
}

type CreateCategoryRequest struct {
	Name string `json:"name"`
}

// CreateCategory creates a new category (admin only)
func (ch *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if !auth.IsAdmin() {
		ErrorResponse(w, http.StatusForbidden, "admin access required")
		return
	}

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		ErrorResponse(w, http.StatusBadRequest, "name required")
		return
	}

	category := &model.Category{
		Name: req.Name,
	}

	created, err := ch.categoryStore.CreateCategory(ctx, category, auth.Role)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrInvalidInput {
			ErrorResponse(w, http.StatusBadRequest, "invalid input")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		}
		return
	}

	SuccessResponse(w, http.StatusCreated, "category created", map[string]interface{}{
		"categoryId": created.CategoryID.String(),
		"name":       created.Name,
		"createdAt":  created.CreatedAt,
		"updatedAt":  created.UpdatedAt,
	})
}

// GetCategory retrieves a category by ID (all roles)
func (ch *CategoryHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	categoryIDStr := mux.Vars(r)["id"]
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	category, err := ch.categoryStore.GetCategoryByID(ctx, categoryID)
	if err != nil {
		if err == store.ErrCategoryNotFound {
			ErrorResponse(w, http.StatusNotFound, "category not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "category retrieved", map[string]interface{}{
		"categoryId": category.CategoryID.String(),
		"name":       category.Name,
		"createdAt":  category.CreatedAt,
		"updatedAt":  category.UpdatedAt,
	})
}

// ListCategories retrieves all categories (all roles)
func (ch *CategoryHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	categories, err := ch.categoryStore.ListCategories(ctx)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "database error")
		return
	}

	var response []map[string]interface{}
	for _, c := range categories {
		response = append(response, map[string]interface{}{
			"categoryId": c.CategoryID.String(),
			"name":       c.Name,
			"createdAt":  c.CreatedAt,
			"updatedAt":  c.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "categories retrieved", response)
}

func (ch *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if !auth.IsAdmin() {
		ErrorResponse(w, http.StatusForbidden, "admin access required")
		return
	}

	categoryIDStr := mux.Vars(r)["id"]
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	err = ch.categoryStore.DeleteCategory(ctx, categoryID, auth.Role)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrCategoryNotFound {
			ErrorResponse(w, http.StatusNotFound, "category not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to delete category")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "category deleted", nil)
}


