package models_test

import (
	"testing"

	"app/models"
)

func TestRoleAllows(t *testing.T) {
	cashier := models.User{Role: models.RoleCashier}
	owner := models.User{Role: models.RoleOwner}
	admin := models.User{Role: models.RoleSuperAdmin}

	if cashier.Allows(models.RoleOwner) {
		t.Fatal("a cashier must not pass an owner-only gate")
	}
	if !owner.Allows(models.RoleOwner) {
		t.Fatal("an owner must pass an owner-only gate")
	}
	if !admin.Allows(models.RoleOwner) || !admin.Allows(models.RoleCashier) {
		t.Fatal("a super admin must pass every role gate")
	}
}
