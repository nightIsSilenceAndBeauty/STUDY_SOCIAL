package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"study-social/backend/internal/domain"
)

func (r *Repositories) CreateUserAndSession(
	ctx context.Context,
	nickname, normalized, displayName, passwordHash, sessionID string,
	expiresAt time.Time,
) (domain.User, error) {
	var u domain.User
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return u, err
	}
	defer tx.Rollback(ctx)

	const query = `
		INSERT INTO users (nickname, nickname_normalized, password_hash, display_name)
		VALUES ($1, $2, $3, $4)
		RETURNING id::text, nickname, display_name, about,
		          profile_visibility, created_at, updated_at
	`
	err = tx.QueryRow(ctx, query, nickname, normalized, passwordHash, displayName).
		Scan(&u.ID, &u.Nickname, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return domain.User{}, fmt.Errorf("%w: nickname already exists", domain.ErrConflict)
		}
		return domain.User{}, err
	}

	const createSession = `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)
	`
	if _, err = tx.Exec(ctx, createSession, sessionID, u.ID, expiresAt); err != nil {
		return domain.User{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.User{}, err
	}

	return u, nil
}

func (r *Repositories) UserByNickname(ctx context.Context, nickname string) (domain.User, string, error) {
	var u domain.User
	var hash string
	const query = `
		SELECT id::text, nickname, password_hash, display_name, about,
		       profile_visibility, created_at, updated_at
		FROM users
		WHERE nickname_normalized = $1
	`
	normalized := strings.ToLower(strings.TrimSpace(nickname))
	err := r.DB.QueryRow(ctx, query, normalized).
		Scan(&u.ID, &u.Nickname, &hash, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, "", domain.ErrNotFound
	}
	return u, hash, err
}

func (r *Repositories) UserByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	const query = `
		SELECT id::text, nickname, display_name, about,
		       profile_visibility, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	err := r.DB.QueryRow(ctx, query, id).
		Scan(&u.ID, &u.Nickname, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (r *Repositories) UserIDByNickname(ctx context.Context, nickname string) (string, error) {
	var id string
	const query = `SELECT id::text FROM users WHERE nickname_normalized = $1`
	normalized := strings.ToLower(strings.TrimSpace(nickname))
	e := r.DB.QueryRow(ctx, query, normalized).Scan(&id)
	return id, e
}
