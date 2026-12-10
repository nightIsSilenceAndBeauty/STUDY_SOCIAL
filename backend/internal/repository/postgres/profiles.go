package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"study-social/backend/internal/domain"
)

type rowQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

const visibleUserQuery = `
	SELECT u.id::text, u.nickname, u.display_name, u.about,
	       u.profile_visibility, u.created_at, u.updated_at
	FROM users AS u
	WHERE u.nickname_normalized = $1
	  AND (
		  u.id = $2
		  OR u.profile_visibility = 'public'
		  OR (
			  u.profile_visibility = 'shared_groups'
			  AND EXISTS (
				  SELECT 1
				  FROM chat_members AS profile_member
				  JOIN chats AS chat ON chat.id = profile_member.chat_id
				  JOIN chat_members AS viewer_member ON viewer_member.chat_id = chat.id
				  WHERE chat.kind = 'group'
					AND profile_member.user_id = u.id
					AND viewer_member.user_id = $2
					AND profile_member.left_at IS NULL
					AND viewer_member.left_at IS NULL
			  )
		  )
	  )
`

const publicUserQuery = `
	SELECT u.id::text, u.nickname, u.display_name, u.about,
	       u.profile_visibility, u.created_at, u.updated_at
	FROM users AS u
	WHERE u.nickname_normalized = $1
	  AND u.profile_visibility = 'public'
`

func (r *Repositories) UpdateProfile(ctx context.Context, id string, name, about, visibility *string) (domain.User, error) {
	if visibility != nil && *visibility != "public" && *visibility != "shared_groups" && *visibility != "private" {
		return domain.User{}, domain.ErrInvalid
	}
	var u domain.User
	const query = `
		UPDATE users
		SET display_name = COALESCE($2, display_name),
		    about = COALESCE($3, about),
		    profile_visibility = COALESCE($4, profile_visibility),
		    updated_at = now()
		WHERE id = $1
		RETURNING id::text, nickname, display_name, about,
		          profile_visibility, created_at, updated_at
	`
	err := r.DB.QueryRow(ctx, query, id, name, about, visibility).
		Scan(&u.ID, &u.Nickname, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (r *Repositories) VisibleUser(ctx context.Context, viewer, nickname string) (domain.User, error) {
	return visibleUser(ctx, r.DB, viewer, nickname)
}

func (r *Repositories) PublicUser(ctx context.Context, nickname string) (domain.User, error) {
	return publicUser(ctx, r.DB, nickname)
}

func visibleUser(ctx context.Context, queryer rowQueryer, viewer, nickname string) (domain.User, error) {
	var u domain.User
	normalized := strings.ToLower(strings.TrimSpace(nickname))
	err := queryer.QueryRow(ctx, visibleUserQuery, normalized, viewer).
		Scan(&u.ID, &u.Nickname, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func publicUser(ctx context.Context, queryer rowQueryer, nickname string) (domain.User, error) {
	var u domain.User
	normalized := strings.ToLower(strings.TrimSpace(nickname))
	err := queryer.QueryRow(ctx, publicUserQuery, normalized).
		Scan(&u.ID, &u.Nickname, &u.DisplayName, &u.About,
			&u.Visibility, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}
