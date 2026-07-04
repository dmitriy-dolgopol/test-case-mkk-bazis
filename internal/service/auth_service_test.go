package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestAuthService() (*AuthService, *mockUserRepository) {
	users := newMockUserRepository()
	tokens := NewTokenManager("test-secret", time.Hour)
	return NewAuthService(users, tokens), users
}

func TestAuthService_Register_Success(t *testing.T) {
	svc, _ := newTestAuthService()

	user, err := svc.Register(context.Background(), RegisterInput{
		Email:    "Alice@Example.com",
		Password: "supersecret",
		Name:     "Alice",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID == 0 {
		t.Errorf("expected non-zero user id")
	}
	if user.Email != "alice@example.com" {
		t.Errorf("expected email to be normalized to lowercase, got %q", user.Email)
	}
}

func TestAuthService_Register_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		in   RegisterInput
	}{
		{"empty email", RegisterInput{Email: "", Password: "supersecret", Name: "Alice"}},
		{"invalid email", RegisterInput{Email: "not-an-email", Password: "supersecret", Name: "Alice"}},
		{"short password", RegisterInput{Email: "a@b.com", Password: "short", Name: "Alice"}},
		{"empty name", RegisterInput{Email: "a@b.com", Password: "supersecret", Name: ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestAuthService()
			_, err := svc.Register(context.Background(), tt.in)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	svc, _ := newTestAuthService()
	in := RegisterInput{Email: "dup@example.com", Password: "supersecret", Name: "Dup"}

	if _, err := svc.Register(context.Background(), in); err != nil {
		t.Fatalf("unexpected error on first register: %v", err)
	}

	_, err := svc.Register(context.Background(), in)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate email, got %v", err)
	}
}

func TestAuthService_Register_RepositoryGenericError(t *testing.T) {
	svc, users := newTestAuthService()
	users.createErr = errors.New("db down")

	_, err := svc.Register(context.Background(), RegisterInput{Email: "a@b.com", Password: "supersecret", Name: "A"})
	if err == nil || errors.Is(err, ErrConflict) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestAuthService_Login_RepositoryGenericError(t *testing.T) {
	svc, users := newTestAuthService()
	users.getErr = errors.New("db down")

	_, _, err := svc.Login(context.Background(), LoginInput{Email: "a@b.com", Password: "whatever"})
	if err == nil || errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	svc, _ := newTestAuthService()
	in := RegisterInput{Email: "login@example.com", Password: "supersecret", Name: "Login"}
	if _, err := svc.Register(context.Background(), in); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	token, user, err := svc.Login(context.Background(), LoginInput{Email: in.Email, Password: in.Password})
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}
	if token == "" {
		t.Errorf("expected non-empty token")
	}
	if user.Email != "login@example.com" {
		t.Errorf("unexpected user returned: %+v", user)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	svc, _ := newTestAuthService()
	in := RegisterInput{Email: "wrongpass@example.com", Password: "supersecret", Name: "User"}
	if _, err := svc.Register(context.Background(), in); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	_, _, err := svc.Login(context.Background(), LoginInput{Email: in.Email, Password: "incorrect"})
	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}
}

func TestAuthService_Login_UnknownUser(t *testing.T) {
	svc, _ := newTestAuthService()

	_, _, err := svc.Login(context.Background(), LoginInput{Email: "ghost@example.com", Password: "whatever"})
	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword for unknown user, got %v", err)
	}
}

func TestTokenManager_GenerateAndParse(t *testing.T) {
	tm := NewTokenManager("secret", time.Hour)

	token, err := tm.Generate(42, "user@example.com")
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if claims.UserID != 42 || claims.Email != "user@example.com" {
		t.Errorf("unexpected claims: %+v", claims)
	}
}

func TestTokenManager_ParseInvalidToken(t *testing.T) {
	tm := NewTokenManager("secret", time.Hour)

	if _, err := tm.Parse("not-a-valid-token"); err == nil {
		t.Fatalf("expected error parsing invalid token")
	}
}

func TestTokenManager_ParseExpiredToken(t *testing.T) {
	tm := NewTokenManager("secret", -time.Hour)

	token, err := tm.Generate(1, "a@b.com")
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	if _, err := tm.Parse(token); err == nil {
		t.Fatalf("expected error parsing expired token")
	}
}

func TestTokenManager_ParseWrongSecret(t *testing.T) {
	tm1 := NewTokenManager("secret-1", time.Hour)
	tm2 := NewTokenManager("secret-2", time.Hour)

	token, err := tm1.Generate(1, "a@b.com")
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	if _, err := tm2.Parse(token); err == nil {
		t.Fatalf("expected error parsing token signed with different secret")
	}
}
