package handler

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	TotalPages int         `json:"totalPages"`
}

// Helper to create paginated response
func NewPaginatedResponse(data interface{}, total, limit, offset int) *PaginatedResponse {
	totalPages := (total + limit - 1) / limit
	if totalPages < 1 && total > 0 {
		totalPages = 1
	}
	return &PaginatedResponse{
		Data:       data,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		TotalPages: totalPages,
	}
}
