package domain

import "time"

type Message struct {
	ID              string
	ChatID          string
	SenderID        string
	ClientRequestID string
	Body            string
	CreatedAt       time.Time
}

type MessagePage struct {
	Items      []Message
	NextCursor string
}
