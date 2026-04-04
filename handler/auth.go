package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/drumilbhati/zorvyn-backend/util"
	"github.com/golang-jwt/jwt"
)

type AuthHandler struct {
	userStore *store.UserStore
}

func NewAuthHandler(userStore *store.UserStore) *AuthHandler {
	return &AuthHandler{userStore: userStore}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token     string                 `json:"token"`
	ExpiresAt time.Time              `json:"expiresAt"`
	User      map[string]interface{} `json:"user"`
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /auth/login [post]
func (ah *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
log.Printf("[AUTH] Login attempt from IP: %s", r.RemoteAddr)

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[AUTH] Invalid request body: %v", err)
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log.Printf("[AUTH] Login attempt for username: %s", req.Username)

	if req.Username == "" || req.Password == "" {
		log.Printf("[AUTH] Missing credentials for login")
		ErrorResponse(w, http.StatusBadRequest, "username and password required")
		return
	}

	// Get user by username
	user, err := ah.userStore.GetUserByUsername(ctx, req.Username)
	if err != nil {
		log.Printf("[AUTH] Error getting user %s: %v", req.Username, err)
		if err == store.ErrUserNotFound {
			log.Printf("[AUTH] User not found: %s", req.Username)
			ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "database error")
		return
	}

	log.Printf("[AUTH] User found: %s (status: %s)", req.Username, user.Status)

	// Check user is active
	if user.Status != "active" {
		log.Printf("[AUTH] User inactive: %s (status: %s)", req.Username, user.Status)
		ErrorResponse(w, http.StatusUnauthorized, "user account is inactive")
		return
	}

	// Verify password
	if !util.VerifyPassword(user.PasswordHash, req.Password) {
		log.Printf("[AUTH] Invalid password for user: %s", req.Username)
		ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	log.Printf("[AUTH] Password verified for user: %s", req.Username)

	// Generate JWT token
	expiresAt := time.Now().Add(24 * time.Hour)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		string(middleware.UserIDKey):   user.UserID.String(),
		string(middleware.UserRoleKey): user.Role,
		"exp":                          expiresAt.Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		log.Printf("[AUTH] Token generation failed: %v", err)
		ErrorResponse(w, http.StatusInternalServerError, "token generation failed")
		return
	}

	log.Printf("[AUTH] Login successful for user: %s (role: %s)", req.Username, user.Role)return
	}

	response := LoginResponse{
		Token:     tokenString,
		ExpiresAt: expiresAt,
		User: map[string]interface{}{
			"userId":   user.UserID.String(),
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
			"status":   user.Status,
		},
	}

	SuccessResponse(w, http.StatusOK, "login successful", response)
}
