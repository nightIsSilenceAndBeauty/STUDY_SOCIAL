package domain

import "time"

type ChatKind string

const (
	ChatDirect ChatKind = "direct"
	ChatGroup  ChatKind = "group"
)

type Chat struct {
	ID        string
	Title     string
	OwnerID   string
	Kind      ChatKind
	CreatedAt time.Time
}

type ChatMember struct {
	UserID   string
	Nickname string
	Role     string
	JoinedAt time.Time
}
