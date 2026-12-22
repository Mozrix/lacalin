package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleSuperAdmin Role = "SUPER_ADMIN"
	RoleOwner      Role = "OWNER"
	RoleCashier    Role = "CASHIER"
)

// PINStatus reports how a cashier's POS PIN may be used right now.
type PINStatus string

const (
	PINStatusActive PINStatus = "ACTIVE"
	PINStatusLocked PINStatus = "LOCKED"

	maxPINFailures = 5
	pinLockout     = 15 * time.Minute
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	FullName        string     `json:"full_name"`
	Email           *string    `json:"email"`
	PasswordHash    *string    `json:"-"`
	CashierCode     *string    `json:"cashier_code"`
	PINHash         *string    `json:"-"`
	PINFailAttempts int        `json:"-" db:"pin_failed_attempts,default"`
	PINLockedUntil  *time.Time `json:"-"`
	Role            Role       `json:"role" db:",default"`
	IsActive        bool       `json:"is_active" db:",default"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at" db:",default"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
}

func (User) TableName() string {
	return "users"
}

func (u User) AuthIdentifier() string {
	return u.ID.String()
}

func (u User) AuthPassword() string {
	if u.PasswordHash == nil {
		return ""
	}

	return *u.PasswordHash
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) IsOwner() bool {
	return u.Role == RoleOwner || u.Role == RoleSuperAdmin
}

func (u User) IsSuperAdmin() bool {
	return u.Role == RoleSuperAdmin
}

// Allows reports whether a user's role can reach a route that requires one of
// the given roles, letting a super admin through everywhere.
func (u User) Allows(roles ...Role) bool {
	if u.IsSuperAdmin() {
		return true
	}
	for _, role := range roles {
		if u.Role == role {
			return true
		}
	}

	return false
}

// IsPINLocked reports whether failed PIN attempts have locked the cashier's
// POS sign-in until a later moment.
func (u User) IsPINLocked(now time.Time) bool {
	return u.PINLockedUntil != nil && now.Before(*u.PINLockedUntil)
}

// PINStatus reports whether the cashier may sign in with a PIN now.
func (u User) PINStatus(now time.Time) PINStatus {
	if u.IsPINLocked(now) {
		return PINStatusLocked
	}

	return PINStatusActive
}

// RegisterFailedPIN counts one rejected PIN attempt and locks the cashier for
// the cool-down window once the fifth attempt fails.
func (u *User) RegisterFailedPIN(now time.Time) {
	u.PINFailAttempts++
	if u.PINFailAttempts < maxPINFailures {
		return
	}

	until := now.Add(pinLockout)
	u.PINLockedUntil = &until
}

// ResetPINFailures clears the attempt counter and any active lock after a
// successful sign-in or a PIN reset by the owner.
func (u *User) ResetPINFailures() {
	u.PINFailAttempts = 0
	u.PINLockedUntil = nil
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Users loads the accounts that may hold a session: a deactivated account, or a
// cashier switched off by the owner, is signed out on its next request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}
