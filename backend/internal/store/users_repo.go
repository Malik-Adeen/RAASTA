package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/auth"
)

// UsersRepo persists users; implements auth.UserRepo.
type UsersRepo struct {
	pool *pgxpool.Pool
}

var _ auth.UserRepo = (*UsersRepo)(nil)

func NewUsersRepo(p *pgxpool.Pool) *UsersRepo { return &UsersRepo{pool: p} }

const userCols = `id, name, email, coalesce(phone,''), role, password_hash, created_at,
	coalesce((SELECT NOT r.active FROM riders r WHERE r.user_id = users.id), false)`

func scanUser(row pgx.Row) (auth.User, error) {
	var u auth.User
	var role string
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &role, &u.PasswordHash, &u.CreatedAt, &u.Disabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrNotFound
	}
	u.Role = auth.Role(role)
	return u, err
}

// Create inserts u (email lowercased) and sets ID and CreatedAt.
func (r *UsersRepo) Create(ctx context.Context, u *auth.User) error {
	u.Email = strings.ToLower(u.Email)
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (name, email, phone, password_hash, role)
		 VALUES ($1, $2, NULLIF($3,''), $4, $5) RETURNING id, created_at`,
		u.Name, u.Email, u.Phone, u.PasswordHash, string(u.Role)).Scan(&u.ID, &u.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return auth.ErrEmailTaken
	}
	return err
}

func (r *UsersRepo) GetByEmail(ctx context.Context, email string) (auth.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE email = $1`, strings.ToLower(email)))
}

func (r *UsersRepo) GetByID(ctx context.Context, id string) (auth.User, error) {
	return scanUser(r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}
