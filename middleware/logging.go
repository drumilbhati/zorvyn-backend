package middleware

import (
	"log"
	"net/http"
	"time"
)

// LoggingResponseWriter wraps http.ResponseWriter to capture status code
type LoggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *LoggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware logs all API requests and responses
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Get auth context if available
		auth := GetAuthContext(r)
		userInfo := "anonymous"
		if auth != nil {
			userInfo = auth.UserID.String()[:8] + " (" + auth.Role + ")"
		}

		// Wrap response writer to capture status code
		lrw := &LoggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Log request
		log.Printf("[REQUEST] %s %s %s | User: %s | IP: %s",
			r.Method,
			r.RequestURI,
			r.Proto,
			userInfo,
			r.RemoteAddr,
		)

		// Call next handler
		next.ServeHTTP(lrw, r)

		// Log response
		duration := time.Since(start).Milliseconds()
		log.Printf("[RESPONSE] %s %s | Status: %d | Duration: %dms",
			r.Method,
			r.RequestURI,
			lrw.statusCode,
			duration,
		)
	})
}
