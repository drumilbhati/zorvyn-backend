package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	appdb "github.com/drumilbhati/zorvyn-backend/database"
	_ "github.com/drumilbhati/zorvyn-backend/docs"
	"github.com/drumilbhati/zorvyn-backend/handler"
	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title Zorvyn Backend API
// @version 1.0
// @description Secure finance dashboard backend with role-based access control
// @termsOfService http://swagger.io/terms/
// @contact.name Drumil Bhati
// @contact.email drumilbhati5@gmail.com
// @license.name MIT
// @host 54.156.143.219:3000
// @BasePath /api
// @schemes http https
// @securityDefinitions.apiKey BearerAuth
// @in header
// @name Authorization
// @description Enter JWT token in format: Bearer <your_token>

const port = ":3000"

type healthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func healthHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		response := healthResponse{Status: "ok", DB: "connected"}
		statusCode := http.StatusOK

		if err := db.PingContext(ctx); err != nil {
			response.Status = "degraded"
			response.DB = "disconnected"
			statusCode = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(response)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	db, err := appdb.NewPostgresDB()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	// Initialize stores
	userStore := store.NewUserStore(db)
	transactionStore := store.NewTransactionStore(db)
	categoryStore := store.NewCategoryStore(db)
	dashboardStore := store.NewDashboardStore(db)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userStore)
	userHandler := handler.NewUserHandler(userStore)
	transactionHandler := handler.NewTransactionHandler(transactionStore, categoryStore)
	categoryHandler := handler.NewCategoryHandler(categoryStore)
	dashboardHandler := handler.NewDashboardHandler(dashboardStore)

	// Initialize rate limiters
	// Strict limit for login (prevent brute force attacks)
	loginLimiter := middleware.NewRateLimiter(2, 1) // 2 requests/sec, burst of 1
	// Global limit for all requests
	globalLimiter := middleware.NewRateLimiter(10, 5) // 10 requests/sec, burst of 5

	// Create router
	r := mux.NewRouter()

	// Health endpoint (no auth required, no rate limit)
	r.HandleFunc("/api/health", healthHandler(db)).Methods(http.MethodGet)

	// Auth endpoint with strict rate limit
	authRouter := r.PathPrefix("/api/auth").Subrouter()
	authRouter.Use(globalLimiter.Middleware)
	authRouter.Use(loginLimiter.Middleware)
	authRouter.HandleFunc("/login", authHandler.Login).Methods(http.MethodPost)

	// User endpoints (protected)
	userRouter := r.PathPrefix("/api/users").Subrouter()
	userRouter.Use(globalLimiter.Middleware)
	userRouter.Use(middleware.AuthMiddleware)
	userRouter.HandleFunc("", userHandler.ListUsers).Methods(http.MethodGet)
	userRouter.HandleFunc("", userHandler.CreateUser).Methods(http.MethodPost)
	userRouter.HandleFunc("/{id}", userHandler.GetUser).Methods(http.MethodGet)
	userRouter.HandleFunc("/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	userRouter.HandleFunc("/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	// Transaction endpoints (protected)
	transactionRouter := r.PathPrefix("/api/transactions").Subrouter()
	transactionRouter.Use(globalLimiter.Middleware)
	transactionRouter.Use(middleware.AuthMiddleware)
	transactionRouter.HandleFunc("", transactionHandler.CreateTransaction).Methods(http.MethodPost)
	transactionRouter.HandleFunc("/{id}", transactionHandler.GetTransaction).Methods(http.MethodGet)
	transactionRouter.HandleFunc("/{id}", transactionHandler.UpdateTransaction).Methods(http.MethodPut)
	transactionRouter.HandleFunc("/{id}", transactionHandler.DeleteTransaction).Methods(http.MethodDelete)

	// User transactions endpoints
	userTransactionRouter := r.PathPrefix("/api/users/{userId}/transactions").Subrouter()
	userTransactionRouter.Use(globalLimiter.Middleware)
	userTransactionRouter.Use(middleware.AuthMiddleware)
	userTransactionRouter.HandleFunc("", transactionHandler.ListUserTransactions).Methods(http.MethodGet)
	userTransactionRouter.HandleFunc("/type/{type}", transactionHandler.ListUserTransactionsByType).Methods(http.MethodGet)
	userTransactionRouter.HandleFunc("/category/{categoryId}", transactionHandler.ListUserTransactionsByCategory).Methods(http.MethodGet)
	userTransactionRouter.HandleFunc("/range", transactionHandler.ListUserTransactionsByDateRange).Methods(http.MethodGet)

	// Category endpoints (protected)
	categoryRouter := r.PathPrefix("/api/categories").Subrouter()
	categoryRouter.Use(globalLimiter.Middleware)
	categoryRouter.Use(middleware.AuthMiddleware)
	categoryRouter.HandleFunc("", categoryHandler.ListCategories).Methods(http.MethodGet)
	categoryRouter.HandleFunc("", categoryHandler.CreateCategory).Methods(http.MethodPost)
	categoryRouter.HandleFunc("/{id}", categoryHandler.GetCategory).Methods(http.MethodGet)
	categoryRouter.HandleFunc("/{id}", categoryHandler.DeleteCategory).Methods(http.MethodDelete)

	// Dashboard endpoints (protected)
	dashboardRouter := r.PathPrefix("/api/users/{userId}/dashboard").Subrouter()
	dashboardRouter.Use(globalLimiter.Middleware)
	dashboardRouter.Use(middleware.AuthMiddleware)
	dashboardRouter.HandleFunc("/overview", dashboardHandler.GetOverview).Methods(http.MethodGet)
	dashboardRouter.HandleFunc("/category-summary", dashboardHandler.GetCategorySummary).Methods(http.MethodGet)
	dashboardRouter.HandleFunc("/recent-activity", dashboardHandler.GetRecentActivity).Methods(http.MethodGet)
	dashboardRouter.HandleFunc("/monthly-trend", dashboardHandler.GetMonthlyTrend).Methods(http.MethodGet)
	dashboardRouter.HandleFunc("/weekly-trend", dashboardHandler.GetWeeklyTrend).Methods(http.MethodGet)

	// Swagger documentation endpoint (no auth required)
	// Serve Swagger UI at /swagger/
	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("http://54.156.143.219:3000/swagger.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("list"),
	))
	// Static swagger.json file
	r.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "./docs/swagger.json")
	})

	listenAddr := os.Getenv("PORT")
	if listenAddr == "" {
		listenAddr = port
	}

	log.Printf("server listening on %s", listenAddr)
	log.Fatal(http.ListenAndServe(listenAddr, middleware.LoggingMiddleware(corsMiddleware(r))))
}
