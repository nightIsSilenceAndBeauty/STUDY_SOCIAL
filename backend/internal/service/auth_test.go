package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"study-social/backend/internal/domain"
)

// authRepositoryStub replaces the database so AuthService can be tested alone.
type authRepositoryStub struct {
	createUserAndSession func(context.Context, string, string, string, string, string, time.Time) (domain.User, error)
	userByNickname       func(context.Context, string) (domain.User, string, error)
	createSession        func(context.Context, string, string, time.Time) error
	sessionUser          func(context.Context, string) (string, error)
	deleteSession        func(context.Context, string) error
}

func (stub authRepositoryStub) CreateUserAndSession(
	ctx context.Context,
	nickname, normalized, displayName, passwordHash, sessionID string,
	expiresAt time.Time,
) (domain.User, error) {
	return stub.createUserAndSession(ctx, nickname, normalized, displayName, passwordHash, sessionID, expiresAt)
}

func (stub authRepositoryStub) UserByNickname(ctx context.Context, nickname string) (domain.User, string, error) {
	return stub.userByNickname(ctx, nickname)
}

func (stub authRepositoryStub) CreateSession(ctx context.Context, sessionID, userID string, expiresAt time.Time) error {
	return stub.createSession(ctx, sessionID, userID, expiresAt)
}

func (stub authRepositoryStub) SessionUser(ctx context.Context, sessionID string) (string, error) {
	return stub.sessionUser(ctx, sessionID)
}

func (stub authRepositoryStub) DeleteSession(ctx context.Context, sessionID string) error {
	return stub.deleteSession(ctx, sessionID)
}

func TestAuthServiceRegisterHashesPasswordAndSession(t *testing.T) {
	wantUser := domain.User{ID: "user-id", Nickname: "Alice"}
	var storedNickname, storedNormalized, storedDisplayName, storedPasswordHash, storedSessionID string
	var storedExpiry time.Time
	createSessionCalled := false

	repository := authRepositoryStub{
		createUserAndSession: func(
			_ context.Context,
			nickname, normalized, displayName, passwordHash, sessionID string,
			expiresAt time.Time,
		) (domain.User, error) {
			storedNickname = nickname
			storedNormalized = normalized
			storedDisplayName = displayName
			storedPasswordHash = passwordHash
			storedSessionID = sessionID
			storedExpiry = expiresAt
			return wantUser, nil
		},
		createSession: func(context.Context, string, string, time.Time) error {
			createSessionCalled = true
			return nil
		},
	}
	service := AuthService{Repo: repository, SessionTTL: time.Hour}

	gotUser, token, err := service.Register(context.Background(), " Alice ", "Alice Smith", "password-123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if gotUser.ID != wantUser.ID {
		t.Fatalf("Register() user ID = %q, want %q", gotUser.ID, wantUser.ID)
	}
	if token == "" || len(token) != 43 {
		t.Fatalf("token length = %d, want 43", len(token))
	}
	if storedNickname != "Alice" || storedNormalized != "alice" {
		t.Fatalf("stored nickname values = (%q, %q), want (Alice, alice)", storedNickname, storedNormalized)
	}
	if storedDisplayName != "Alice Smith" {
		t.Fatalf("stored display name = %q, want Alice Smith", storedDisplayName)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedPasswordHash), []byte("password-123")); err != nil {
		t.Fatalf("stored password hash is invalid: %v", err)
	}
	if storedSessionID == token || len(storedSessionID) != 64 {
		t.Fatalf("stored session ID should be a 64-character hash, got %q", storedSessionID)
	}
	if !storedExpiry.After(time.Now()) {
		t.Fatalf("session expiry = %s, want a future time", storedExpiry)
	}
	if createSessionCalled {
		t.Fatal("Register() should create the user and session in one repository transaction")
	}
}

func TestAuthServiceLoginRejectsInvalidCredentials(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	tests := []struct {
		name             string
		userByNicknameFn func(context.Context, string) (domain.User, string, error)
	}{
		{
			name: "unknown nickname",
			userByNicknameFn: func(context.Context, string) (domain.User, string, error) {
				return domain.User{}, "", domain.ErrNotFound
			},
		},
		{
			name: "wrong password",
			userByNicknameFn: func(context.Context, string) (domain.User, string, error) {
				return domain.User{ID: "user-id"}, string(passwordHash), nil
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			createSessionCalled := false
			repository := authRepositoryStub{
				userByNickname: test.userByNicknameFn,
				createSession: func(context.Context, string, string, time.Time) error {
					createSessionCalled = true
					return nil
				},
			}
			service := AuthService{Repo: repository}

			_, _, err := service.Login(context.Background(), "alice", "wrong-password")
			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
			}
			if createSessionCalled {
				t.Fatal("Login() created a session for invalid credentials")
			}
		})
	}
}

func TestAuthServiceLoginReturnsRepositoryFailure(t *testing.T) {
	databaseError := errors.New("database unavailable")
	repository := authRepositoryStub{
		userByNickname: func(context.Context, string) (domain.User, string, error) {
			return domain.User{}, "", databaseError
		},
	}
	service := AuthService{Repo: repository}

	_, _, err := service.Login(context.Background(), "alice", "password-123")
	if !errors.Is(err, databaseError) {
		t.Fatalf("Login() error = %v, want database error", err)
	}
	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("Login() mapped a repository failure to invalid credentials")
	}
}

func TestAuthServiceLoginStoresHashedSessionID(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password-123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}
	var storedSessionID string
	repository := authRepositoryStub{
		userByNickname: func(context.Context, string) (domain.User, string, error) {
			return domain.User{ID: "user-id"}, string(passwordHash), nil
		},
		createSession: func(_ context.Context, sessionID, userID string, _ time.Time) error {
			storedSessionID = sessionID
			if userID != "user-id" {
				t.Fatalf("session user ID = %q, want user-id", userID)
			}
			return nil
		},
	}
	service := AuthService{Repo: repository, SessionTTL: time.Hour}

	_, token, err := service.Login(context.Background(), "alice", "password-123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if storedSessionID == token || len(storedSessionID) != 64 {
		t.Fatalf("stored session ID should be a 64-character hash, got %q", storedSessionID)
	}
}

func TestAuthServiceAuthenticateMapsMissingSessionToUnauthorized(t *testing.T) {
	repository := authRepositoryStub{
		sessionUser: func(context.Context, string) (string, error) {
			return "", domain.ErrNotFound
		},
	}
	service := AuthService{Repo: repository}

	_, err := service.Authenticate(context.Background(), "session-token")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}
