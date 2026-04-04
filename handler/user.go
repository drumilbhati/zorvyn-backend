package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/model"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/drumilbhati/zorvyn-backend/util"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type UserHandler struct {
	userStore *store.UserStore
}

func NewUserHandler(userStore *store.UserStore) *UserHandler {
	return &UserHandler{userStore: userStore}
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UpdateUserRequest struct {
	Username *string `json:"username,omitempty"`
	Email    *string `json:"email,omitempty"`
	Role     *string `json:"role,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user account (admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body CreateUserRequest true "User details"
// @Success 201 {object} model.User
// @Failure 400 {object} Response
// @Failure 403 {object} Response
// @Router /users [post]
func (uh *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		log.Printf("[USER] CreateUser: Unauthorized request")
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if !auth.IsAdmin() {
		log.Printf("[USER] CreateUser: Non-admin user %s attempted to create user", auth.UserID.String()[:8])
		ErrorResponse(w, http.StatusForbidden, "admin access required")
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[USER] CreateUser: Invalid request body: %v", err)
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log.Printf("[USER] CreateUser: Admin %s creating user: %s (role: %s)", auth.UserID.String()[:8], req.Username, req.Role)

	// Validate input
	if req.Username == "" || req.Email == "" || req.Password == "" || req.Role == "" {
		log.Printf("[USER] CreateUser: Missing required fields for user: %s", req.Username)
		ErrorResponse(w, http.StatusBadRequest, "username, email, password, and role required")
		return
	}

	if !ValidateUsername(req.Username) {
		log.Printf("[USER] CreateUser: Invalid username format: %s", req.Username)
	if !ValidateUsername(req.Username) {
		ErrorResponse(w, http.StatusBadRequest, "username must be 3-50 characters, alphanumeric with - and _")
		return
	}

	if !ValidateEmail(req.Email) {
		ErrorResponse(w, http.StatusBadRequest, "invalid email format")
		return
	}

	if !ValidatePassword(req.Password) {
		ErrorResponse(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	// Hash password
	hash, err := util.HashPassword(req.Password)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "password hashing failed")
		return
	}

	// Create user
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role,
		Status:       "active",
	}

	created, err := uh.userStore.CreateUser(ctx, user, auth.Role)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrUserAlreadyExists {
			ErrorResponse(w, http.StatusConflict, "username or email already exists")
		} else if err == store.ErrInvalidRole {
			ErrorResponse(w, http.StatusBadRequest, "invalid role")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to create user")
		}
		return
	}

	SuccessResponse(w, http.StatusCreated, "user created", map[string]interface{}{
		"userId":   created.UserID.String(),
		"username": created.Username,
		"email":    created.Email,
		"role":     created.Role,
		"status":   created.Status,
	})
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get a specific user (admin only)
// @Tags users
// @Security Bearer
// @Param id path string true "User ID"
// @Success 200 {object} model.User
// @Failure 404 {object} Response
// @Failure 403 {object} Response
// @Router /users/{id} [get]
func (uh *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["id"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	user, err := uh.userStore.GetUserByID(ctx, userID, auth.UserID, auth.Role)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "cannot view other users' data")
		} else if err == store.ErrUserNotFound {
			ErrorResponse(w, http.StatusNotFound, "user not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "user retrieved", map[string]interface{}{
		"userId":    user.UserID.String(),
		"username":  user.Username,
		"email":     user.Email,
		"role":      user.Role,
		"status":    user.Status,
		"createdAt": user.CreatedAt,
		"updatedAt": user.UpdatedAt,
	})
}

// ListUsers godoc
// @Summary List all users
// @Description Get paginated list of all users (admin only)
// @Tags users
// @Security Bearer
// @Param limit query int false "Items per page (default 10, max 100)"
// @Param offset query int false "Pagination offset (default 0)"
// @Success 200 {object} PaginatedResponse
// @Failure 403 {object} Response
// @Router /users [get]
func (uh *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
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

	users, total, err := uh.userStore.ListUsers(ctx, auth.Role, limit, offset)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "database error")
		}
		return
	}

	var response []map[string]interface{}
	for _, u := range users {
		response = append(response, map[string]interface{}{
			"userId":    u.UserID.String(),
			"username":  u.Username,
			"email":     u.Email,
			"role":      u.Role,
			"status":    u.Status,
			"createdAt": u.CreatedAt,
			"updatedAt": u.UpdatedAt,
		})
	}

	SuccessResponse(w, http.StatusOK, "users retrieved", NewPaginatedResponse(response, total, limit, offset))
}

// UpdateUser godoc
// @Summary Update a user
// @Description Update user details (admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "User ID"
// @Param request body UpdateUserRequest true "Updated user details"
// @Success 200 {object} model.User
// @Failure 400 {object} Response
// @Failure 403 {object} Response
// @Router /users/{id} [put]
func (uh *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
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

	userIDStr := mux.Vars(r)["id"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Build updates map
	updates := make(map[string]interface{})

	if req.Username != nil {
		if !ValidateUsername(*req.Username) {
			ErrorResponse(w, http.StatusBadRequest, "username must be 3-50 characters, alphanumeric with - and _")
			return
		}
		updates["username"] = *req.Username
	}

	if req.Email != nil {
		if !ValidateEmail(*req.Email) {
			ErrorResponse(w, http.StatusBadRequest, "invalid email format")
			return
		}
		updates["email"] = *req.Email
	}

	if req.Role != nil {
		updates["role"] = *req.Role
	}

	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if len(updates) == 0 {
		ErrorResponse(w, http.StatusBadRequest, "no fields to update")
		return
	}

	updated, err := uh.userStore.UpdateUser(ctx, userID, auth.Role, updates)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrUserNotFound {
			ErrorResponse(w, http.StatusNotFound, "user not found")
		} else if err == store.ErrInvalidRole {
			ErrorResponse(w, http.StatusBadRequest, "invalid role")
		} else if err == store.ErrInvalidStatus {
			ErrorResponse(w, http.StatusBadRequest, "invalid status")
		} else if err == store.ErrUserAlreadyExists {
			ErrorResponse(w, http.StatusConflict, "username or email already exists")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to update user")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "user updated", map[string]interface{}{
		"userId":    updated.UserID.String(),
		"username":  updated.Username,
		"email":     updated.Email,
		"role":      updated.Role,
		"status":    updated.Status,
		"createdAt": updated.CreatedAt,
		"updatedAt": updated.UpdatedAt,
	})
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user by ID (admin only)
// @Tags users
// @Security Bearer
// @Param id path string true "User ID"
// @Success 204
// @Failure 403 {object} Response
// @Failure 404 {object} Response
// @Router /users/{id} [delete]
func (uh *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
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

	userIDStr := mux.Vars(r)["id"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	err = uh.userStore.DeleteUser(ctx, userID, auth.Role)
	if err != nil {
		if err == store.ErrUnauthorized {
			ErrorResponse(w, http.StatusForbidden, "admin access required")
		} else if err == store.ErrUserNotFound {
			ErrorResponse(w, http.StatusNotFound, "user not found")
		} else {
			ErrorResponse(w, http.StatusInternalServerError, "failed to delete user")
		}
		return
	}

	SuccessResponse(w, http.StatusOK, "user deleted", nil)
}
