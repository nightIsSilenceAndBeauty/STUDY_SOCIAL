package domain

import "time"

type ChatKind string

const (
	ChatDirect ChatKind = "direct"
	ChatGroup  ChatKind = "group"
)

type Chat struct {
	ID              string
	Title           string
	OwnerID         string
	Kind            ChatKind
	PeerNickname    string
	PeerDisplayName string
	CreatedAt       time.Time
}

type ChatMember struct {
	UserID      string
	Nickname    string
	DisplayName string
	Role        string
	JoinedAt    time.Time
}
