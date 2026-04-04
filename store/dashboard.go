package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type DashboardStore struct {
	db *sql.DB
}

func NewDashboardStore(db *sql.DB) *DashboardStore {
	return &DashboardStore{db: db}
}

type Summary struct {
	TotalIncome  float64 `json:"totalIncome"`
	TotalExpense float64 `json:"totalExpense"`
	NetBalance   float64 `json:"netBalance"`
}

type CategorySummary struct {
	CategoryID   uuid.UUID `json:"categoryId"`
	CategoryName string    `json:"categoryName"`
	Total        float64   `json:"total"`
	Count        int       `json:"count"`
}

type RecentActivity struct {
	TransactionID   uuid.UUID `json:"transactionId"`
	Amount          float64   `json:"amount"`
	Type            string    `json:"type"`
	CategoryName    *string   `json:"categoryName,omitempty"`
	Description     *string   `json:"description,omitempty"`
	TransactionDate time.Time `json:"transactionDate"`
}

type TrendData struct {
	Period    string  `json:"period"`
	Income    float64 `json:"income"`
	Expense   float64 `json:"expense"`
	NetChange float64 `json:"netChange"`
}

// GetSummary returns total income, expense, and net balance for a user
func (ds *DashboardStore) GetSummary(ctx context.Context, userID uuid.UUID) (*Summary, error) {
	summary := &Summary{}

	query := `
		SELECT
			COALESCE(SUM(CASE WHEN transactiontype = 'Income' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN transactiontype = 'Expense' THEN amount ELSE 0 END), 0) AS total_expense
		FROM transactions
		WHERE userid = $1
	`

	err := ds.db.QueryRowContext(ctx, query, userID).Scan(
		&summary.TotalIncome,
		&summary.TotalExpense,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	summary.NetBalance = summary.TotalIncome - summary.TotalExpense
	return summary, nil
}

// GetCategorySummary returns totals grouped by category with pagination
func (ds *DashboardStore) GetCategorySummary(ctx context.Context, userID uuid.UUID, limit, offset int) ([]CategorySummary, int, error) {
	// Get total count of categories
	countQuery := `
		SELECT COUNT(DISTINCT c.category_id)
		FROM categories c
	`
	var total int
	err := ds.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT
			c.categoryid,
			c.name,
			COALESCE(SUM(t.amount), 0) AS total,
			COUNT(t.transactionid) AS count
		FROM categories c
		LEFT JOIN transactions t ON c.categoryid = t.categoryid AND t.userid = $1
		GROUP BY c.categoryid, c.name
		ORDER BY total DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := ds.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var summaries []CategorySummary
	for rows.Next() {
		var cs CategorySummary
		if err := rows.Scan(&cs.CategoryID, &cs.CategoryName, &cs.Total, &cs.Count); err != nil {
			return nil, 0, err
		}
		summaries = append(summaries, cs)
	}

	return summaries, total, rows.Err()
}

// GetRecentActivity returns latest transactions with pagination
func (ds *DashboardStore) GetRecentActivity(ctx context.Context, userID uuid.UUID, limit, offset int) ([]RecentActivity, int, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM transactions WHERE userid = $1`
	var total int
	err := ds.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT
			t.transactionid,
			t.amount,
			t.transactiontype,
			c.name,
			t.description,
			t.transactiondate
		FROM transactions t
		LEFT JOIN categories c ON t.categoryid = c.categoryid
		WHERE t.userid = $1
		ORDER BY t.transactiondate DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := ds.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var activities []RecentActivity
	for rows.Next() {
		var ra RecentActivity
		if err := rows.Scan(&ra.TransactionID, &ra.Amount, &ra.Type, &ra.CategoryName, &ra.Description, &ra.TransactionDate); err != nil {
			return nil, 0, err
		}
		activities = append(activities, ra)
	}

	return activities, total, rows.Err()
}

// GetMonthlyTrend returns monthly income, expense, and net change
func (ds *DashboardStore) GetMonthlyTrend(ctx context.Context, userID uuid.UUID, months int) ([]TrendData, error) {
	query := `
		SELECT
			TO_CHAR(DATE_TRUNC('month', t.transactiondate), 'YYYY-MM') AS period,
			COALESCE(SUM(CASE WHEN t.transactiontype = 'Income' THEN t.amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN t.transactiontype = 'Expense' THEN t.amount ELSE 0 END), 0) AS expense
		FROM transactions t
		WHERE t.userid = $1
			AND t.transactiondate >= CURRENT_DATE - INTERVAL '1 month' * $2
		GROUP BY DATE_TRUNC('month', t.transaction_date)
		ORDER BY period ASC
	`

	rows, err := ds.db.QueryContext(ctx, query, userID, months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []TrendData
	for rows.Next() {
		var td TrendData
		var income, expense float64
		if err := rows.Scan(&td.Period, &income, &expense); err != nil {
			return nil, err
		}
		td.Income = income
		td.Expense = expense
		td.NetChange = income - expense
		trends = append(trends, td)
	}

	return trends, rows.Err()
}

// GetWeeklyTrend returns weekly income, expense, and net change
func (ds *DashboardStore) GetWeeklyTrend(ctx context.Context, userID uuid.UUID, weeks int) ([]TrendData, error) {
	query := `
		SELECT
			TO_CHAR(DATE_TRUNC('week', t.transactiondate), 'YYYY-MM-DD') AS period,
			COALESCE(SUM(CASE WHEN t.transactiontype = 'Income' THEN t.amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN t.transactiontype = 'Expense' THEN t.amount ELSE 0 END), 0) AS expense
		FROM transactions t
		WHERE t.userid = $1
			AND t.transactiondate >= CURRENT_DATE - INTERVAL '1 week' * $2
		GROUP BY DATE_TRUNC('week', t.transaction_date)
		ORDER BY period ASC
	`

	rows, err := ds.db.QueryContext(ctx, query, userID, weeks)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []TrendData
	for rows.Next() {
		var td TrendData
		var income, expense float64
		if err := rows.Scan(&td.Period, &income, &expense); err != nil {
			return nil, err
		}
		td.Income = income
		td.Expense = expense
		td.NetChange = income - expense
		trends = append(trends, td)
	}

	return trends, rows.Err()
}
