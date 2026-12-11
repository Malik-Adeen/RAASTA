package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"raasta/internal/auth"
)

func TestUsersRepoIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	repo := NewUsersRepo(pool)
	email := fmt.Sprintf("Users-Test-%d@X.pk", time.Now().UnixNano())
	u := &auth.User{Name: "T", Email: email, Phone: "0300", Role: auth.RoleCustomer, PasswordHash: "h"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	if u.ID == "" || u.CreatedAt.IsZero() {
		t.Fatalf("id/createdAt not set: %+v", u)
	}
	dup := &auth.User{Name: "T2", Email: email, Role: auth.RoleCustomer, PasswordHash: "h"}
	if err := repo.Create(ctx, dup); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("dup err = %v", err)
	}
	got, err := repo.GetByEmail(ctx, email)
	if err != nil || got.ID != u.ID || got.Email != u.Email || got.Role != auth.RoleCustomer {
		t.Fatalf("by email: %+v %v", got, err)
	}
	if got, err = repo.GetByID(ctx, u.ID); err != nil || got.Phone != "0300" {
		t.Fatalf("by id: %+v %v", got, err)
	}
	if _, err := repo.GetByEmail(ctx, "missing@x.pk"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
	if _, err := repo.GetByID(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("missing id err = %v", err)
	}
}
