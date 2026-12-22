package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// NewTenant is a validated sign-up: the shop and its owner account.
type NewTenant struct {
	BusinessName string
	FullName     string
	Email        string
	PasswordHash string
}

// RegisterTenant creates a shop and its owner account in one transaction so a
// half-registered tenant can never exist.
func RegisterTenant(ctx context.Context, input NewTenant) (models.Tenant, models.User, error) {
	var tenant models.Tenant
	var user models.User

	err := db.Transaction(ctx, func(ctx context.Context) error {
		tenant = models.Tenant{BusinessName: input.BusinessName}
		if err := model.Create(ctx, &tenant); err != nil {
			return err
		}

		email := input.Email
		user = models.User{
			TenantID:     tenant.ID,
			FullName:     input.FullName,
			Email:        &email,
			PasswordHash: &input.PasswordHash,
			Role:         models.RoleOwner,
			IsActive:     true,
		}

		return model.Create(ctx, &user)
	})
	if err != nil {
		return models.Tenant{}, models.User{}, fmt.Errorf("register tenant: %w", err)
	}

	return tenant, user, nil
}
