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
