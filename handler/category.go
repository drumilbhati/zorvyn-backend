package handler

import (
	"context"
	"encoding/json"
	"log"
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

// CreateCategory godoc
// @Summary Create a new category
// @Description Create a new expense category (admin only)
// @Tags categories
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body CreateCategoryRequest true "Category details"
// @Success 201 {object} model.Category
// @Failure 400 {object} Response
// @Failure 403 {object} Response
// @Router /categories [post]
func (ch *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		log.Printf("[CATEGORY] CreateCategory: Unauthorized request")
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if !auth.IsAdmin() {
		log.Printf("[CATEGORY] CreateCategory: Non-admin user %s attempted to create category", auth.UserID.String()[:8])
		ErrorResponse(w, http.StatusForbidden, "admin access required")
		return
	}

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[CATEGORY] CreateCategory: Invalid request body: %v", err)
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log.Printf("[CATEGORY] CreateCategory: Admin %s creating category: %s", auth.UserID.String()[:8], req.Name)

	if req.Name == "" {
		log.Printf("[CATEGORY] CreateCategory: Missing category name")
		ErrorResponse(w, http.StatusBadRequest, "name required")
		return
	}

	category := &model.Category{
		Name: req.Name,
	}

	created, err := ch.categoryStore.CreateCategory(ctx, category, auth.Role)
	if err != nil {
		log.Printf("[CATEGORY] CreateCategory: Error creating category %s: %v", req.Name, err)
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrInvalidInput {
			ErrorResponse(w, http.StatusBadRequest, "invalid input")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		}
		return
	}

	log.Printf("[CATEGORY] CreateCategory: Successfully created category %s (ID: %s)", req.Name, created.CategoryID.String()[:8])

	SuccessResponse(w, http.StatusCreated, "category created", map[string]interface{}{
		"categoryId": created.CategoryID.String(),
		"name":       created.Name,
		"createdAt":  created.CreatedAt,
		"updatedAt":  created.UpdatedAt,
	})
}

// GetCategory godoc
// @Summary Get a category
// @Description Get a specific category by ID
// @Tags categories
// @Security Bearer
// @Param id path string true "Category ID"
// @Success 200 {object} model.Category
// @Failure 404 {object} Response
// @Router /categories/{id} [get]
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

// ListCategories godoc
// @Summary List all categories
// @Description Get list of all categories with pagination
// @Tags categories
// @Security Bearer
// @Param limit query int false "Items per page (default 10, max 100)"
// @Param offset query int false "Pagination offset (default 0)"
// @Success 200 {object} PaginatedResponse
// @Router /categories [get]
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

// DeleteCategory godoc
// @Summary Delete a category
// @Description Delete a category by ID (admin only)
// @Tags categories
// @Security Bearer
// @Param id path string true "Category ID"
// @Success 204
// @Failure 403 {object} Response
// @Failure 404 {object} Response
// @Router /categories/{id} [delete]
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
