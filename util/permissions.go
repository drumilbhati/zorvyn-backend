package util

import (
	"github.com/google/uuid"
)

// Permission checks - clean, simple, and explicit
type Permissions struct {
	UserID uuid.UUID
	Role   string
}

// CanManageUsers checks if user can create/update/delete users
func (p *Permissions) CanManageUsers() bool {
	return p.Role == "Admin"
}

// CanCreateTransaction checks if user can create transactions
func (p *Permissions) CanCreateTransaction() bool {
	// Only admins can create transactions, analysts cannot
	return p.Role == "Admin"
}

// CanUpdateTransaction checks if user can update transactions
func (p *Permissions) CanUpdateTransaction(ownerID uuid.UUID) bool {
	// Only admins can update transactions, analysts cannot
	return p.Role == "Admin"
}

// CanDeleteTransaction checks if user can delete transactions
func (p *Permissions) CanDeleteTransaction(ownerID uuid.UUID) bool {
	// Only admins can delete transactions, analysts cannot
	return p.Role == "Admin"
}

// CanViewTransaction checks if user can view a transaction
func (p *Permissions) CanViewTransaction(ownerID uuid.UUID) bool {
	// Analysts and Admins can view all transactions
	// Viewers cannot view transactions
	if p.Role == "Viewer" {
		return false
	}
	return p.Role == "Admin" || p.Role == "Analyst"
}

// CanViewDashboard checks if user can access dashboard
func (p *Permissions) CanViewDashboard() bool {
	// All roles can view dashboard data limited to their access level
	return p.Role == "Admin" || p.Role == "Analyst" || p.Role == "Viewer"
}
