package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	email := fake.Unique().Email()
	password := fake.Password()

	return models.User{
		FullName:     fake.Name(),
		Email:        &email,
		PasswordHash: &password,
		Role:         models.RoleOwner,
		IsActive:     true,
	}
}).For("tenant", Tenant)

func Cashier(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleCashier
}
