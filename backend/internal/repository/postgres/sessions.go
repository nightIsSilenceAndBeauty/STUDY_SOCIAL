package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"study-social/backend/internal/domain"
)

func (r *Repositories) CreateSession(ctx context.Context, id, userID string, expiry time.Time) error {
	const query = `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)
	`
	_, err := r.DB.Exec(ctx, query, id, userID, expiry)
	return err
}

func (r *Repositories) SessionUser(ctx context.Context, id string) (string, error) {
	var user string
	const query = `
		SELECT user_id::text
		FROM sessions
		WHERE id = $1 AND expires_at > now()
	`
	err := r.DB.QueryRow(ctx, query, id).Scan(&user)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return user, err
}

func (r *Repositories) DeleteSession(ctx context.Context, id string) error {
	const query = `DELETE FROM sessions WHERE id = $1`
	_, err := r.DB.Exec(ctx, query, id)
	return err
}
