package util

import (
	"testing"

	"github.com/google/uuid"
)

func TestCanManageUsers_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}

	if !admin.CanManageUsers() {
		t.Fatal("Admin should be able to manage users")
	}
}

func TestCanManageUsers_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}

	if analyst.CanManageUsers() {
		t.Fatal("Analyst should NOT be able to manage users")
	}
}

func TestCanManageUsers_Viewer(t *testing.T) {
	viewer := &Permissions{
		UserID: uuid.New(),
		Role:   "Viewer",
	}

	if viewer.CanManageUsers() {
		t.Fatal("Viewer should NOT be able to manage users")
	}
}

func TestCanCreateTransaction_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}

	if !admin.CanCreateTransaction() {
		t.Fatal("Admin should be able to create transactions")
	}
}

func TestCanCreateTransaction_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}

	if analyst.CanCreateTransaction() {
		t.Fatal("Analyst should NOT be able to create transactions")
	}
}

func TestCanCreateTransaction_Viewer(t *testing.T) {
	viewer := &Permissions{
		UserID: uuid.New(),
		Role:   "Viewer",
	}

	if viewer.CanCreateTransaction() {
		t.Fatal("Viewer should NOT be able to create transactions")
	}
}

func TestCanUpdateTransaction_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}
	ownerID := uuid.New()

	if !admin.CanUpdateTransaction(ownerID) {
		t.Fatal("Admin should be able to update any transaction")
	}
}

func TestCanUpdateTransaction_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}
	ownerID := uuid.New()

	if analyst.CanUpdateTransaction(ownerID) {
		t.Fatal("Analyst should NOT be able to update transactions")
	}
}

func TestCanDeleteTransaction_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}
	ownerID := uuid.New()

	if !admin.CanDeleteTransaction(ownerID) {
		t.Fatal("Admin should be able to delete any transaction")
	}
}

func TestCanDeleteTransaction_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}
	ownerID := uuid.New()

	if analyst.CanDeleteTransaction(ownerID) {
		t.Fatal("Analyst should NOT be able to delete transactions")
	}
}

func TestCanViewTransaction_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}
	ownerID := uuid.New()

	if !admin.CanViewTransaction(ownerID) {
		t.Fatal("Admin should be able to view any transaction")
	}
}

func TestCanViewTransaction_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}
	ownerID := uuid.New()

	if !analyst.CanViewTransaction(ownerID) {
		t.Fatal("Analyst should be able to view any transaction")
	}
}

func TestCanViewTransaction_Viewer(t *testing.T) {
	viewer := &Permissions{
		UserID: uuid.New(),
		Role:   "Viewer",
	}
	ownerID := uuid.New()

	if viewer.CanViewTransaction(ownerID) {
		t.Fatal("Viewer should NOT be able to view transactions")
	}
}

func TestCanViewDashboard_Admin(t *testing.T) {
	admin := &Permissions{
		UserID: uuid.New(),
		Role:   "Admin",
	}

	if !admin.CanViewDashboard() {
		t.Fatal("Admin should be able to view dashboard")
	}
}

func TestCanViewDashboard_Analyst(t *testing.T) {
	analyst := &Permissions{
		UserID: uuid.New(),
		Role:   "Analyst",
	}

	if !analyst.CanViewDashboard() {
		t.Fatal("Analyst should be able to view dashboard")
	}
}

func TestCanViewDashboard_Viewer(t *testing.T) {
	viewer := &Permissions{
		UserID: uuid.New(),
		Role:   "Viewer",
	}

	if !viewer.CanViewDashboard() {
		t.Fatal("Viewer should be able to view dashboard")
	}
}

func TestPermissions_AllRoles(t *testing.T) {
	roles := []string{"Admin", "Analyst", "Viewer"}
	userID := uuid.New()

	for _, role := range roles {
		p := &Permissions{UserID: userID, Role: role}

		// All roles should be able to view dashboard
		if !p.CanViewDashboard() {
			t.Fatalf("%s should be able to view dashboard", role)
		}
	}
}
