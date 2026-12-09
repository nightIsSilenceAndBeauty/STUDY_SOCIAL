package postgres

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"study-social/backend/internal/domain"
)

func (r *Repositories) SendMessage(ctx context.Context, user, chat, key, body string) (domain.Message, error) {
	var m domain.Message
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return m, e
	}
	defer tx.Rollback(ctx)
	var active bool
	const lockMembership = `
		SELECT left_at IS NULL
		FROM chat_members
		WHERE chat_id = $1 AND user_id = $2
		FOR UPDATE
	`
	e = tx.QueryRow(ctx, lockMembership, chat, user).Scan(&active)
	if errors.Is(e, pgx.ErrNoRows) || (e == nil && !active) {
		return m, domain.ErrForbidden
	}
	if e != nil {
		return m, e
	}
	const insertMessage = `
		INSERT INTO messages (chat_id, sender_id, client_request_id, body)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (sender_id, client_request_id) DO NOTHING
		RETURNING id::text, chat_id::text, sender_id::text,
		          client_request_id::text, body, created_at
	`
	e = tx.QueryRow(ctx, insertMessage, chat, user, key, strings.TrimSpace(body)).
		Scan(&m.ID, &m.ChatID, &m.SenderID, &m.ClientRequestID, &m.Body, &m.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		const findMessage = `
			SELECT id::text, chat_id::text, sender_id::text,
			       client_request_id::text, body, created_at
			FROM messages
			WHERE sender_id = $1 AND client_request_id = $2
		`
		e = tx.QueryRow(ctx, findMessage, user, key).
			Scan(&m.ID, &m.ChatID, &m.SenderID, &m.ClientRequestID, &m.Body, &m.CreatedAt)
		if e == nil && m.ChatID != chat {
			return domain.Message{}, fmt.Errorf("%w: request ID already belongs to another chat", domain.ErrConflict)
		}
	}
	if e == nil {
		e = tx.Commit(ctx)
		return m, e
	}
	if errors.Is(e, pgx.ErrNoRows) {
		return m, domain.ErrForbidden
	}
	return m, e
}

func (r *Repositories) Messages(ctx context.Context, user, chat, cursor string, limit int) (domain.MessagePage, error) {
	var p domain.MessagePage
	createdBefore, idBefore, err := decodeCursor(cursor)
	if err != nil {
		return p, err
	}
	active, e := r.IsActiveMember(ctx, user, chat)
	if e != nil {
		return p, e
	}
	if !active {
		return p, domain.ErrForbidden
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	const query = `
		SELECT id::text, chat_id::text, sender_id::text,
		       client_request_id::text, body, created_at
		FROM messages
		WHERE chat_id = $1
		  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $4
	`
	var timeParam any
	var idParam any
	if !createdBefore.IsZero() {
		timeParam = createdBefore
		idParam = idBefore
	}
	rows, e := r.DB.Query(ctx, query, chat, timeParam, idParam, limit+1)
	if e != nil {
		return p, e
	}
	defer rows.Close()
	for rows.Next() {
		var m domain.Message
		if e = rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.ClientRequestID, &m.Body, &m.CreatedAt); e != nil {
			return p, e
		}
		p.Items = append(p.Items, m)
	}
	if e = rows.Err(); e != nil {
		return p, e
	}
	if len(p.Items) > limit {
		last := p.Items[limit-1]
		p.Items = p.Items[:limit]
		p.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return p, nil
}

func encodeCursor(t time.Time, id string) string {
	payload := fmt.Appendf(nil, "%s|%s", t.UTC().Format(time.RFC3339Nano), id)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeCursor(c string) (time.Time, string, error) {
	if c == "" {
		return time.Time{}, "", nil
	}
	b, e := base64.RawURLEncoding.DecodeString(c)
	if e != nil {
		return time.Time{}, "", domain.ErrInvalidCursor
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, "", domain.ErrInvalidCursor
	}
	createdBefore, e := time.Parse(time.RFC3339Nano, parts[0])
	if e != nil {
		return time.Time{}, "", domain.ErrInvalidCursor
	}
	var id pgtype.UUID
	if e := id.Scan(parts[1]); e != nil {
		return time.Time{}, "", domain.ErrInvalidCursor
	}
	return createdBefore, parts[1], nil
}

func (r *Repositories) ChatRecipients(ctx context.Context, chat string) ([]string, error) {
	rows, e := r.DB.Query(ctx, `SELECT user_id::text FROM chat_members WHERE chat_id=$1 AND left_at IS NULL`, chat)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *Repositories) IsActiveMember(ctx context.Context, user, chat string) (bool, error) {
	var ok bool
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM chat_members
			WHERE user_id = $1 AND chat_id = $2 AND left_at IS NULL
		)
	`
	e := r.DB.QueryRow(ctx, query, user, chat).Scan(&ok)
	return ok, e
}
