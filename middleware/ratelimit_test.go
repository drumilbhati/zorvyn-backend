package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(5, 2)

	if limiter == nil {
		t.Fatal("NewRateLimiter should return non-nil limiter")
	}

	// Can't directly test private fields, but verify it works by making requests
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatal("newly created limiter should allow first request")
	}
}

func TestRateLimiter_Middleware_AllowFirstRequest(t *testing.T) {
	limiter := NewRateLimiter(10, 5)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestRateLimiter_Middleware_ExceedsLimit(t *testing.T) {
	// Very restrictive: 1 request per second, burst of 1
	limiter := NewRateLimiter(1, 1)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "192.168.1.1:8080"
	w1 := httptest.NewRecorder()

	// First request should succeed
	handler.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first request should succeed, got status %d", w1.Code)
	}

	// Second request immediately after should fail (no tokens available)
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "192.168.1.1:8080"
	w2 := httptest.NewRecorder()

	handler.ServeHTTP(w2, req2)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request should be rate limited, got status %d", w2.Code)
	}
}

func TestRateLimiter_Middleware_DifferentIPs(t *testing.T) {
	// Restrictive: 1 token per second, burst of 1
	limiter := NewRateLimiter(1, 1)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First IP makes first request
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "192.168.1.1:8080"
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatal("first request from IP1 should succeed")
	}

	// Second IP makes first request (should succeed - separate bucket)
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "192.168.1.2:8080"
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatal("first request from IP2 should succeed (different IP)")
	}
}

func TestGetClientIP_RemoteAddr(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"

	ip := getClientIP(req)

	if ip != "192.168.1.1" {
		t.Fatalf("IP mismatch: expected 192.168.1.1, got %s", ip)
	}
}

func TestGetClientIP_XForwardedFor(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	req.RemoteAddr = "192.168.1.1:8080"

	ip := getClientIP(req)

	if ip != "203.0.113.1" {
		t.Fatalf("should prefer X-Forwarded-For: got %s", ip)
	}
}

func TestGetClientIP_XRealIP(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Real-IP", "203.0.113.2")
	req.RemoteAddr = "192.168.1.1:8080"

	ip := getClientIP(req)

	if ip != "203.0.113.2" {
		t.Fatalf("should use X-Real-IP when X-Forwarded-For missing: got %s", ip)
	}
}

func TestGetClientIP_PreferForwardedOver(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	req.Header.Set("X-Real-IP", "203.0.113.2")
	req.RemoteAddr = "192.168.1.1:8080"

	ip := getClientIP(req)

	if ip != "203.0.113.1" {
		t.Fatalf("should prefer X-Forwarded-For over X-Real-IP: got %s", ip)
	}
}

func TestRateLimiter_Headers(t *testing.T) {
	limiter := NewRateLimiter(1, 1)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Exceed rate limit
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "192.168.1.1:8080"
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "192.168.1.1:8080"
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	// Check rate limit headers
	if w2.Code == http.StatusTooManyRequests {
		if w2.Header().Get("Retry-After") == "" {
			t.Fatal("should include Retry-After header")
		}
	}
}

func TestRateLimiter_TokenRefill(t *testing.T) {
	// 10 tokens per second, burst of 1
	limiter := NewRateLimiter(10, 1)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ip := "192.168.1.1:8080"

	// Use first burst token
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = ip
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatal("first request should succeed")
	}

	// Second request immediately should fail
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = ip
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Fatal("immediate second request should be rate limited")
	}

	// Wait for tokens to refill (100+ ms for 10 req/s = 0.1s per token)
	time.Sleep(150 * time.Millisecond)

	// Third request after refill should succeed
	req3 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req3.RemoteAddr = ip
	w3 := httptest.NewRecorder()
	handler.ServeHTTP(w3, req3)

	if w3.Code != http.StatusOK {
		t.Fatalf("third request after token refill should succeed, got %d", w3.Code)
	}
}
