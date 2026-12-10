package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"study-social/backend/internal/domain"
)

func (r *Repositories) CreateGroup(ctx context.Context, owner, title string, members []string) (domain.Chat, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return domain.Chat{}, fmt.Errorf("%w: invalid group title", domain.ErrInvalid)
	}
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return domain.Chat{}, e
	}
	defer tx.Rollback(ctx)
	var c domain.Chat
	const createChat = `
		INSERT INTO chats (kind, title, owner_id)
		VALUES ('group', $1, $2)
		RETURNING id::text, kind, title, owner_id::text, created_at
	`
	e = tx.QueryRow(ctx, createChat, title, owner).
		Scan(&c.ID, &c.Kind, &c.Title, &c.OwnerID, &c.CreatedAt)
	if e != nil {
		return c, e
	}
	const addOwner = `INSERT INTO chat_members (chat_id, user_id, role) VALUES ($1, $2, 'owner')`
	if _, e = tx.Exec(ctx, addOwner, c.ID, owner); e != nil {
		return c, e
	}
	for _, n := range members {
		member, err := visibleUser(ctx, tx, owner, n)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c, fmt.Errorf("%w: group member not found or profile is private", domain.ErrNotFound)
			}
			return c, err
		}
		if _, e = tx.Exec(ctx, addGroupMemberQuery, c.ID, member.ID); e != nil {
			return c, e
		}
	}
	e = tx.Commit(ctx)
	return c, e
}

const addGroupMemberQuery = `
	INSERT INTO chat_members (chat_id, user_id)
	VALUES ($1, $2)
	ON CONFLICT (chat_id, user_id) DO UPDATE
	SET left_at = NULL, joined_at = now()
`

func (r *Repositories) Direct(ctx context.Context, a, nickname string) (domain.Chat, error) {
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return domain.Chat{}, e
	}
	defer tx.Rollback(ctx)
	user, e := visibleUser(ctx, tx, a, nickname)
	if e != nil {
		if errors.Is(e, domain.ErrNotFound) {
			return domain.Chat{}, domain.ErrNotFound
		}
		return domain.Chat{}, e
	}
	b := user.ID
	if a == b {
		return domain.Chat{}, fmt.Errorf("%w: cannot create a direct chat with yourself", domain.ErrInvalid)
	}
	low, high := a, b
	if low > high {
		low, high = high, low
	}
	var c domain.Chat
	const findOrCreate = `
		INSERT INTO chats (kind, direct_user_low, direct_user_high)
		VALUES ('direct', $1, $2)
		ON CONFLICT (direct_user_low, direct_user_high) WHERE kind = 'direct'
		DO UPDATE SET direct_user_low = EXCLUDED.direct_user_low
		RETURNING id::text, kind, title, created_at
	`
	e = tx.QueryRow(ctx, findOrCreate, low, high).
		Scan(&c.ID, &c.Kind, &c.Title, &c.CreatedAt)
	c.OwnerID = ""
	if e != nil {
		return c, e
	}
	c.Kind = domain.ChatDirect
	c.PeerNickname = user.Nickname
	c.PeerDisplayName = user.DisplayName
	const addParticipants = `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2), ($1, $3)
		ON CONFLICT (chat_id, user_id) DO UPDATE
		SET left_at = NULL,
		    joined_at = CASE
		        WHEN chat_members.left_at IS NOT NULL THEN now()
		        ELSE chat_members.joined_at
		    END
	`
	_, e = tx.Exec(ctx, addParticipants, c.ID, low, high)
	if e != nil {
		return c, e
	}
	e = tx.Commit(ctx)
	return c, e
}

func (r *Repositories) AddMember(ctx context.Context, actor, chat, nick string) error {
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var kind, owner string
	const ownerAndUser = `
		SELECT c.kind, c.owner_id::text
		FROM chats AS c
		WHERE c.id = $1 AND c.owner_id = $2
		FOR UPDATE OF c
	`
	e = tx.QueryRow(ctx, ownerAndUser, chat, actor).Scan(&kind, &owner)
	if e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return domain.ErrForbidden
		}
		return e
	}
	if kind != "group" || owner != actor {
		return domain.ErrForbidden
	}
	member, e := visibleUser(ctx, tx, actor, nick)
	if e != nil {
		if errors.Is(e, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return e
	}
	_, e = tx.Exec(ctx, addGroupMemberQuery, chat, member.ID)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func (r *Repositories) RemoveMember(ctx context.Context, actor, chat, user string) error {
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var owner string
	const lockGroup = `
		SELECT owner_id::text
		FROM chats
		WHERE id = $1 AND kind = 'group'
		FOR UPDATE
	`
	if e = tx.QueryRow(ctx, lockGroup, chat).Scan(&owner); e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return domain.ErrForbidden
		}
		return e
	}
	if owner != actor || user == owner {
		return domain.ErrForbidden
	}
	const removeMember = `
		UPDATE chat_members
		SET left_at = now()
		WHERE chat_id = $1 AND user_id = $2 AND left_at IS NULL
	`
	tag, e := tx.Exec(ctx, removeMember, chat, user)
	if e == nil && tag.RowsAffected() == 0 {
		return domain.ErrForbidden
	}
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func (r *Repositories) ListChats(ctx context.Context, user string) ([]domain.Chat, error) {
	const query = `
		SELECT c.id::text, c.kind, c.title,
		       COALESCE(c.owner_id::text, ''), COALESCE(peer.nickname, ''),
	       CASE
	           WHEN peer.profile_visibility = 'public'
	             OR (
	                 peer.profile_visibility = 'shared_groups'
	                 AND EXISTS (
	                     SELECT 1
	                     FROM chat_members AS peer_member
	                     JOIN chats AS shared_chat ON shared_chat.id = peer_member.chat_id
	                     JOIN chat_members AS viewer_member ON viewer_member.chat_id = shared_chat.id
	                     WHERE shared_chat.kind = 'group'
	                       AND peer_member.user_id = peer.id
	                       AND viewer_member.user_id = $1
	                       AND peer_member.left_at IS NULL
	                       AND viewer_member.left_at IS NULL
	                 )
	             )
	           THEN COALESCE(peer.display_name, '')
	           ELSE ''
	       END,
	       c.created_at
		FROM chats AS c
		JOIN chat_members AS m ON m.chat_id = c.id
		LEFT JOIN users AS peer
		  ON c.kind = 'direct'
		 AND peer.id = CASE
		       WHEN c.direct_user_low = $1 THEN c.direct_user_high
		       ELSE c.direct_user_low
		     END
		WHERE m.user_id = $1 AND m.left_at IS NULL
		ORDER BY c.created_at DESC
	`
	rows, e := r.DB.Query(ctx, query, user)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Chat{}
	for rows.Next() {
		var c domain.Chat
		if e = rows.Scan(
			&c.ID,
			&c.Kind,
			&c.Title,
			&c.OwnerID,
			&c.PeerNickname,
			&c.PeerDisplayName,
			&c.CreatedAt,
		); e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repositories) ListMembers(ctx context.Context, user, chat string) ([]domain.ChatMember, error) {
	const query = `
		SELECT member.user_id::text,
		       users.nickname,
		       CASE
		           WHEN users.profile_visibility IN ('public', 'shared_groups')
		           THEN COALESCE(NULLIF(BTRIM(users.display_name), ''), '')
		           ELSE ''
		       END,
		       member.role,
		       member.joined_at
		FROM chats
	JOIN chat_members AS viewer
	  ON viewer.chat_id = chats.id
	 AND viewer.user_id = $2
	 AND viewer.left_at IS NULL
	JOIN chat_members AS member
	  ON member.chat_id = chats.id
	 AND member.left_at IS NULL
	JOIN users
	  ON users.id = member.user_id
	WHERE chats.id = $1
	  AND chats.kind = 'group'
	ORDER BY member.role = 'owner' DESC, member.joined_at, users.nickname_normalized
	`
	rows, err := r.DB.Query(ctx, query, chat, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]domain.ChatMember, 0)
	for rows.Next() {
		var member domain.ChatMember
		if err = rows.Scan(
			&member.UserID,
			&member.Nickname,
			&member.DisplayName,
			&member.Role,
			&member.JoinedAt,
		); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, domain.ErrForbidden
	}
	return members, nil
}
