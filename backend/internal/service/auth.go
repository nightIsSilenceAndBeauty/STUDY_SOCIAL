package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"study-social/backend/internal/domain"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	Repo       AuthRepository
	SessionTTL time.Duration
}

type AuthRepository interface {
	CreateUserAndSession(context.Context, string, string, string, string, string, time.Time) (domain.User, error)
	UserByNickname(context.Context, string) (domain.User, string, error)
	CreateSession(context.Context, string, string, time.Time) error
	SessionUser(context.Context, string) (string, error)
	DeleteSession(context.Context, string) error
}

func (s *AuthService) Register(ctx context.Context, nickname, displayName, password string) (domain.User, string, error) {
	nickname = strings.TrimSpace(nickname)
	displayName = strings.TrimSpace(displayName)
	normalized := strings.ToLower(nickname)
	if len(normalized) < 3 || len(normalized) > 32 || displayName == "" || utf8.RuneCountInString(displayName) > 80 || password == "" || len(password) > 72 {
		return domain.User{}, "", fmt.Errorf("%w: invalid registration data", domain.ErrInvalid)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	token, err := newToken()
	if err != nil {
		return domain.User{}, "", err
	}
	expiresAt := time.Now().Add(s.SessionTTL)
	user, err := s.Repo.CreateUserAndSession(
		ctx,
		nickname,
		normalized,
		displayName,
		string(hash),
		sessionHash(token),
		expiresAt,
	)
	if err != nil {
		return domain.User{}, "", err
	}
	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, nickname, password string) (domain.User, string, error) {
	u, hash, err := s.Repo.UserByNickname(ctx, nickname)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil) {
		return domain.User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, "", err
	}
	token, err := newToken()
	if err != nil {
		return u, "", err
	}
	expiresAt := time.Now().Add(s.SessionTTL)
	if err = s.Repo.CreateSession(ctx, sessionHash(token), u.ID, expiresAt); err != nil {
		return domain.User{}, "", err
	}
	return u, token, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (string, error) {
	userID, err := s.Repo.SessionUser(ctx, sessionHash(token))
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.ErrUnauthorized
	}
	return userID, err
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.Repo.DeleteSession(ctx, sessionHash(token))
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func sessionHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
