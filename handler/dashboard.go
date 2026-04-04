package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/drumilbhati/zorvyn-backend/middleware"
	"github.com/drumilbhati/zorvyn-backend/store"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type DashboardHandler struct {
	dashboardStore *store.DashboardStore
}

func NewDashboardHandler(dashboardStore *store.DashboardStore) *DashboardHandler {
	return &DashboardHandler{dashboardStore: dashboardStore}
}

// GetOverview returns summary (total income, expense, balance)
func (dh *DashboardHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Check access: user can only see own data, admin can see any
	if auth.Role != "Admin" && auth.UserID != userID {
		ErrorResponse(w, http.StatusForbidden, "cannot view other users' dashboard")
		return
	}

	summary, err := dh.dashboardStore.GetSummary(ctx, userID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to fetch summary")
		return
	}

	SuccessResponse(w, http.StatusOK, "overview retrieved", summary)
}

// GetCategorySummary returns totals by category with pagination
func (dh *DashboardHandler) GetCategorySummary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Check access
	if auth.Role != "Admin" && auth.UserID != userID {
		ErrorResponse(w, http.StatusForbidden, "cannot view other users' dashboard")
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

	summaries, total, err := dh.dashboardStore.GetCategorySummary(ctx, userID, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to fetch category summary")
		return
	}

	SuccessResponse(w, http.StatusOK, "category summary retrieved", NewPaginatedResponse(summaries, total, limit, offset))
}

// GetRecentActivity returns latest transactions with pagination
func (dh *DashboardHandler) GetRecentActivity(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Check access
	if auth.Role != "Admin" && auth.UserID != userID {
		ErrorResponse(w, http.StatusForbidden, "cannot view other users' dashboard")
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

	activities, total, err := dh.dashboardStore.GetRecentActivity(ctx, userID, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to fetch recent activity")
		return
	}

	SuccessResponse(w, http.StatusOK, "recent activity retrieved", NewPaginatedResponse(activities, total, limit, offset))
}

// GetMonthlyTrend returns monthly trend data
func (dh *DashboardHandler) GetMonthlyTrend(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Check access
	if auth.Role != "Admin" && auth.UserID != userID {
		ErrorResponse(w, http.StatusForbidden, "cannot view other users' dashboard")
		return
	}

	months := 12
	if monthsStr := r.URL.Query().Get("months"); monthsStr != "" {
		if m, err := strconv.Atoi(monthsStr); err == nil && m > 0 && m <= 60 {
			months = m
		}
	}

	trends, err := dh.dashboardStore.GetMonthlyTrend(ctx, userID, months)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to fetch monthly trend")
		return
	}

	SuccessResponse(w, http.StatusOK, "monthly trend retrieved", trends)
}

// GetWeeklyTrend returns weekly trend data
func (dh *DashboardHandler) GetWeeklyTrend(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	auth := middleware.GetAuthContext(r)
	if auth == nil {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userIDStr := mux.Vars(r)["userId"]
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Check access
	if auth.Role != "Admin" && auth.UserID != userID {
		ErrorResponse(w, http.StatusForbidden, "cannot view other users' dashboard")
		return
	}

	weeks := 12
	if weeksStr := r.URL.Query().Get("weeks"); weeksStr != "" {
		if w, err := strconv.Atoi(weeksStr); err == nil && w > 0 && w <= 104 {
			weeks = w
		}
	}

	trends, err := dh.dashboardStore.GetWeeklyTrend(ctx, userID, weeks)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to fetch weekly trend")
		return
	}

	SuccessResponse(w, http.StatusOK, "weekly trend retrieved", trends)
}
