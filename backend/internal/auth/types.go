// Package auth: users, roles, bcrypt passwords, HS256 JWTs.
package auth

import (
	"context"
	"errors"
	"time"
)

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleDispatcher Role = "dispatcher"
	RoleRider      Role = "rider"
	RoleAdmin      Role = "admin"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountDisabled    = errors.New("account deactivated")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidToken       = errors.New("invalid token")
	ErrNotFound           = errors.New("user not found")
	ErrValidation         = errors.New("validation failed")
)

type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone,omitempty"`
	Role         Role   `json:"role"`
	PasswordHash string `json:"-"`
	// Disabled is true for a rider an admin has deactivated; they cannot log in.
	Disabled  bool      `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}

// Claims is what a verified token says about the caller.
type Claims struct {
	UserID string
	Role   Role
}

// UserRepo is implemented by store.UsersRepo.
type UserRepo interface {
	Create(ctx context.Context, u *User) error                  // sets ID, CreatedAt; ErrEmailTaken on unique violation
	GetByEmail(ctx context.Context, email string) (User, error) // ErrNotFound
	GetByID(ctx context.Context, id string) (User, error)       // ErrNotFound
}

type ctxKey struct{}

// WithClaims returns ctx carrying c.
func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// FromContext returns the claims set by the auth middleware.
func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}
