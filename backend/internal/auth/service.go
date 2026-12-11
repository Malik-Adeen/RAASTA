package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService registers users, checks credentials and issues/verifies JWTs.
type AuthService struct {
	users  UserRepo
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewAuthService panics if the secret is shorter than 32 bytes (config error).
func NewAuthService(users UserRepo, secret []byte, ttl time.Duration) *AuthService {
	if len(secret) < 32 {
		panic("auth: JWT secret must be at least 32 bytes")
	}
	return &AuthService{users: users, secret: secret, ttl: ttl, now: time.Now}
}

// dummyHash is compared against for unknown emails to keep timing similar.
var dummyHash, _ = HashPassword("dummy-password-for-timing")

// Register creates a customer account and returns it with a token.
func (s *AuthService) Register(ctx context.Context, name, email, phone, password string) (User, string, error) {
	u, err := s.CreateUser(ctx, name, email, phone, password, RoleCustomer)
	if err != nil {
		return User{}, "", err
	}
	tok, err := s.IssueToken(u)
	if err != nil {
		return User{}, "", err
	}
	return u, tok, nil
}

// CreateUser creates a user with any role (admin/seed use).
func (s *AuthService) CreateUser(ctx context.Context, name, email, phone, password string, role Role) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" {
		return User{}, fmt.Errorf("%w: name is required", ErrValidation)
	}
	if !strings.Contains(email, "@") {
		return User{}, fmt.Errorf("%w: invalid email", ErrValidation)
	}
	switch role {
	case RoleCustomer, RoleDispatcher, RoleRider, RoleAdmin:
	default:
		return User{}, fmt.Errorf("%w: invalid role", ErrValidation)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	u := User{Name: name, Email: email, Phone: strings.TrimSpace(phone), Role: role, PasswordHash: hash}
	if err := s.users.Create(ctx, &u); err != nil {
		return User{}, err
	}
	return u, nil
}

// Login returns the user and a token; unknown email and wrong password give the same error.
func (s *AuthService) Login(ctx context.Context, email, password string) (User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			CheckPassword(dummyHash, password)
			return User{}, "", ErrInvalidCredentials
		}
		return User{}, "", err
	}
	if !CheckPassword(u.PasswordHash, password) {
		return User{}, "", ErrInvalidCredentials
	}
	// Checked after the password so the answer does not reveal which emails exist.
	if u.Disabled {
		return User{}, "", ErrAccountDisabled
	}
	tok, err := s.IssueToken(u)
	if err != nil {
		return User{}, "", err
	}
	return u, tok, nil
}

// Me loads the user with the given id.
func (s *AuthService) Me(ctx context.Context, id string) (User, error) {
	return s.users.GetByID(ctx, id)
}

type tokenClaims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

// IssueToken signs an HS256 token for u.
func (s *AuthService) IssueToken(u User) (string, error) {
	now := s.now()
	c := tokenClaims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

// Verify accepts only valid HS256 tokens; any failure is ErrInvalidToken.
func (s *AuthService) Verify(token string) (Claims, error) {
	var c tokenClaims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithTimeFunc(s.now),
		jwt.WithExpirationRequired(),
	)
	if err != nil || c.Subject == "" {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: c.Subject, Role: c.Role}, nil
}
