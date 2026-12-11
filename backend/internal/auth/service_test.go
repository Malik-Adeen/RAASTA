package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakeRepo struct {
	byEmail map[string]User
	n       int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{byEmail: map[string]User{}} }

func (f *fakeRepo) Create(_ context.Context, u *User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return ErrEmailTaken
	}
	f.n++
	u.ID = "u" + string(rune('0'+f.n))
	u.CreatedAt = time.Now()
	f.byEmail[u.Email] = *u
	return nil
}

func (f *fakeRepo) GetByEmail(_ context.Context, e string) (User, error) {
	if u, ok := f.byEmail[e]; ok {
		return u, nil
	}
	return User{}, ErrNotFound
}

func (f *fakeRepo) GetByID(_ context.Context, id string) (User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}

var secret = []byte(strings.Repeat("s", 32))

func newSvc() *AuthService { return NewAuthService(newFakeRepo(), secret, time.Hour) }

func TestRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := newSvc()
	u, tok, err := s.Register(ctx, " Ali ", " Ali@Example.COM ", "0300", "password1")
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != RoleCustomer || u.Email != "ali@example.com" {
		t.Fatalf("user = %+v", u)
	}
	c, err := s.Verify(tok)
	if err != nil || c.UserID != u.ID || c.Role != RoleCustomer {
		t.Fatalf("claims = %+v err = %v", c, err)
	}
	u2, tok2, err := s.Login(ctx, "ALI@example.com", "password1")
	if err != nil || u2.ID != u.ID {
		t.Fatalf("login: %v", err)
	}
	if _, err := s.Verify(tok2); err != nil {
		t.Fatal(err)
	}
	if me, err := s.Me(ctx, u.ID); err != nil || me.ID != u.ID {
		t.Fatalf("me: %v", err)
	}
	if _, _, err := s.Register(ctx, "Ali", "ali@example.com", "", "password1"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("dup err = %v", err)
	}
}

func TestRegisterValidation(t *testing.T) {
	s := newSvc()
	for _, tc := range []struct{ name, email, pw string }{
		{"", "a@b.c", "password1"},
		{"A", "nope", "password1"},
		{"A", "a@b.c", "short"},
	} {
		if _, _, err := s.Register(context.Background(), tc.name, tc.email, "", tc.pw); !errors.Is(err, ErrValidation) {
			t.Errorf("%+v: err = %v", tc, err)
		}
	}
}

func TestLoginSameError(t *testing.T) {
	ctx := context.Background()
	s := newSvc()
	if _, err := s.CreateUser(ctx, "D", "d@x.pk", "", "password1", RoleDispatcher); err != nil {
		t.Fatal(err)
	}
	_, _, e1 := s.Login(ctx, "d@x.pk", "wrongpass1")
	_, _, e2 := s.Login(ctx, "nobody@x.pk", "password1")
	if !errors.Is(e1, ErrInvalidCredentials) || e1 != e2 {
		t.Fatalf("e1=%v e2=%v", e1, e2)
	}
}

func TestVerifyRejects(t *testing.T) {
	s := newSvc()
	u := User{ID: "u1", Role: RoleAdmin}
	tok, _ := s.IssueToken(u)

	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, tokenClaims{Role: RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, tokenClaims{Role: RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}).
		SignedString(secret)

	past := newSvc()
	past.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _ := past.IssueToken(u)

	other := NewAuthService(newFakeRepo(), []byte(strings.Repeat("x", 32)), time.Hour)
	wrongKey, _ := other.IssueToken(u)

	for name, bad := range map[string]string{
		"tampered":  tok[:len(tok)-2] + "xx",
		"none":      none,
		"hs512":     hs512,
		"expired":   expired,
		"wrong key": wrongKey,
		"garbage":   "not.a.jwt",
		"empty":     "",
	} {
		if _, err := s.Verify(bad); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestShortSecretPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	NewAuthService(newFakeRepo(), []byte("short"), time.Hour)
}

func TestLoginDisabledRider(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	s := NewAuthService(repo, []byte("0123456789abcdef0123456789abcdef"), time.Hour)
	if _, err := s.CreateUser(ctx, "R", "r@x.pk", "", "password1", RoleRider); err != nil {
		t.Fatal(err)
	}
	u := repo.byEmail["r@x.pk"]
	u.Disabled = true
	repo.byEmail["r@x.pk"] = u
	if _, _, err := s.Login(ctx, "r@x.pk", "password1"); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("right password, disabled: got %v", err)
	}
	// A wrong password still gets the generic answer, so deactivation is not revealed to guessers.
	if _, _, err := s.Login(ctx, "r@x.pk", "wrongpass1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password, disabled: got %v", err)
	}
}
