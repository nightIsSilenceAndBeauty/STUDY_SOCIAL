package dto

import (
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
)

type SendMessageRequest struct {
	ClientRequestID string `json:"client_request_id"`
	Body            string `json:"body"`
}

type MessageResponse struct {
	ID        string `json:"id"`
	ChatID    string `json:"chat_id"`
	SenderID  string `json:"sender_id"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

type MessagePageResponse struct {
	Items      []MessageResponse `json:"items"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

func (request SendMessageRequest) Validate() error {
	if request.ClientRequestID == "" {
		return errors.New("client_request_id: поле обязательно")
	}
	var id pgtype.UUID
	if err := id.Scan(request.ClientRequestID); err != nil {
		return errors.New("client_request_id: ожидается UUID")
	}
	if err := validateRequiredText("body", request.Body, 10000); err != nil {
		return err
	}
	return nil
}
