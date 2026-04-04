package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestGetAuthContext_Valid(t *testing.T) {
	userID := uuid.New()
	ctx := context.WithValue(context.Background(), UserIDKey, userID)
	ctx = context.WithValue(ctx, UserRoleKey, "Admin")

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = req.WithContext(ctx)

	authCtx := GetAuthContext(req)

	if authCtx == nil {
		t.Fatal("GetAuthContext should return non-nil AuthContext")
	}

	if authCtx.UserID != userID {
		t.Fatalf("UserID mismatch: expected %v, got %v", userID, authCtx.UserID)
	}

	if authCtx.Role != "Admin" {
		t.Fatalf("Role mismatch: expected Admin, got %s", authCtx.Role)
	}
}

func TestGetAuthContext_MissingUserID(t *testing.T) {
	ctx := context.WithValue(context.Background(), UserRoleKey, "Admin")

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = req.WithContext(ctx)

	authCtx := GetAuthContext(req)

	if authCtx != nil {
		t.Fatal("GetAuthContext should return nil when UserID is missing")
	}
}

func TestGetAuthContext_MissingRole(t *testing.T) {
	userID := uuid.New()
	ctx := context.WithValue(context.Background(), UserIDKey, userID)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = req.WithContext(ctx)

	authCtx := GetAuthContext(req)

	if authCtx != nil {
		t.Fatal("GetAuthContext should return nil when Role is missing")
	}
}

func TestGetAuthContext_EmptyContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	authCtx := GetAuthContext(req)

	if authCtx != nil {
		t.Fatal("GetAuthContext should return nil for empty context")
	}
}

func TestAuthContext_IsAdmin_True(t *testing.T) {
	authCtx := &AuthContext{
		UserID: uuid.New(),
		Role:   "Admin",
	}

	if !authCtx.IsAdmin() {
		t.Fatal("IsAdmin should return true for Admin role")
	}
}

func TestAuthContext_IsAdmin_False(t *testing.T) {
	tests := []string{"Analyst", "Viewer"}

	for _, role := range tests {
		authCtx := &AuthContext{
			UserID: uuid.New(),
			Role:   role,
		}

		if authCtx.IsAdmin() {
			t.Fatalf("IsAdmin should return false for %s role", role)
		}
	}
}

func TestAuthContext_IsAnalyst_True(t *testing.T) {
	authCtx := &AuthContext{
		UserID: uuid.New(),
		Role:   "Analyst",
	}

	if !authCtx.IsAnalyst() {
		t.Fatal("IsAnalyst should return true for Analyst role")
	}
}

func TestAuthContext_IsAnalyst_False(t *testing.T) {
	tests := []string{"Admin", "Viewer"}

	for _, role := range tests {
		authCtx := &AuthContext{
			UserID: uuid.New(),
			Role:   role,
		}

		if authCtx.IsAnalyst() {
			t.Fatalf("IsAnalyst should return false for %s role", role)
		}
	}
}

func TestAuthContext_IsViewer_True(t *testing.T) {
	authCtx := &AuthContext{
		UserID: uuid.New(),
		Role:   "Viewer",
	}

	if !authCtx.IsViewer() {
		t.Fatal("IsViewer should return true for Viewer role")
	}
}

func TestAuthContext_IsViewer_False(t *testing.T) {
	tests := []string{"Admin", "Analyst"}

	for _, role := range tests {
		authCtx := &AuthContext{
			UserID: uuid.New(),
			Role:   role,
		}

		if authCtx.IsViewer() {
			t.Fatalf("IsViewer should return false for %s role", role)
		}
	}
}

func TestAuthContext_NilAuthContext_IsAdmin(t *testing.T) {
	var authCtx *AuthContext

	// Should not panic and should return false
	if authCtx.IsAdmin() {
		t.Fatal("nil AuthContext.IsAdmin should return false")
	}
}

func TestAuthContext_NilAuthContext_IsAnalyst(t *testing.T) {
	var authCtx *AuthContext

	// Should not panic and should return false
	if authCtx.IsAnalyst() {
		t.Fatal("nil AuthContext.IsAnalyst should return false")
	}
}

func TestAuthContext_NilAuthContext_IsViewer(t *testing.T) {
	var authCtx *AuthContext

	// Should not panic and should return false
	if authCtx.IsViewer() {
		t.Fatal("nil AuthContext.IsViewer should return false")
	}
}
