package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

type contextKey string

const (
	UserIDKey   contextKey = "userId"
	UserRoleKey contextKey = "userRole"
)

// AuthContext holds authenticated user info
type AuthContext struct {
	UserID uuid.UUID
	Role   string
}

// GetAuthContext extracts authenticated user info from request context
func GetAuthContext(r *http.Request) *AuthContext {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	if !ok {
		return nil
	}
	role, ok := r.Context().Value(UserRoleKey).(string)
	if !ok {
		return nil
	}
	return &AuthContext{UserID: userID, Role: role}
}

// IsAdmin checks if user has Admin role
func (ac *AuthContext) IsAdmin() bool {
	return ac != nil && ac.Role == "Admin"
}

// IsAnalyst checks if user has Analyst role
func (ac *AuthContext) IsAnalyst() bool {
	return ac != nil && ac.Role == "Analyst"
}

// IsViewer checks if user has Viewer role
func (ac *AuthContext) IsViewer() bool {
	return ac != nil && ac.Role == "Viewer"
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get auth header
		authHeader := r.Header.Get("Authorization")
		var tokenString string

		if authHeader != "" {
			// Validate Bearer token format "Bearer <token>"
			headerParts := strings.Fields(authHeader)
			if len(headerParts) != 2 || headerParts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header format", http.StatusBadRequest)
				return
			}
			tokenString = headerParts[1]
		} else {
			tokenString = r.URL.Query().Get("token")
		}

		if tokenString == "" {
			http.Error(w, "Missing authorization token", http.StatusUnauthorized)
			return
		}

		secret := os.Getenv("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})

		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		userIDStr, ok := claims[string(UserIDKey)].(string)
		if !ok {
			http.Error(w, "Invalid userID in token", http.StatusUnauthorized)
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, "Invalid userID format in token", http.StatusUnauthorized)
			return
		}

		role, ok := claims[string(UserRoleKey)].(string)
		if !ok {
			http.Error(w, "Invalid role in token", http.StatusUnauthorized)
			return
		}

		// Validate role is one of the allowed values
		if role != "Admin" && role != "Analyst" && role != "Viewer" {
			http.Error(w, "Invalid role value", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, UserRoleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
