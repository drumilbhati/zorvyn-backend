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

// GetOverview godoc
// @Summary Get dashboard overview
// @Description Get total income, expense, and net balance
// @Tags dashboard
// @Security Bearer
// @Param userId path string true "User ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} Response
// @Router /users/{userId}/dashboard/overview [get]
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

// GetCategorySummary godoc
// @Summary Get category spending summary
// @Description Get breakdown of spending by category
// @Tags dashboard
// @Security Bearer
// @Param userId path string true "User ID"
// @Param limit query int false "Items per page (default 10, max 100)"
// @Param offset query int false "Pagination offset (default 0)"
// @Success 200 {object} PaginatedResponse
// @Router /users/{userId}/dashboard/category-summary [get]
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

// GetRecentActivity godoc
// @Summary Get recent transactions
// @Description Get latest transactions in chronological order
// @Tags dashboard
// @Security Bearer
// @Param userId path string true "User ID"
// @Param limit query int false "Items per page (default 10, max 100)"
// @Param offset query int false "Pagination offset (default 0)"
// @Success 200 {object} PaginatedResponse
// @Router /users/{userId}/dashboard/recent-activity [get]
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

// GetMonthlyTrend godoc
// @Summary Get monthly income/expense trend
// @Description Get income and expense breakdown by month (last 12 months)
// @Tags dashboard
// @Security Bearer
// @Param userId path string true "User ID"
// @Success 200 {object} map[string]interface{}
// @Router /users/{userId}/dashboard/monthly-trend [get]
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

// GetWeeklyTrend godoc
// @Summary Get weekly income/expense trend
// @Description Get income and expense breakdown by week (last 12 weeks)
// @Tags dashboard
// @Security Bearer
// @Param userId path string true "User ID"
// @Success 200 {object} map[string]interface{}
// @Router /users/{userId}/dashboard/weekly-trend [get]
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
