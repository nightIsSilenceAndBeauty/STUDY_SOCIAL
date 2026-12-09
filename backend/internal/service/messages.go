package service

import (
	"context"

	"study-social/backend/internal/domain"
)

type MessageRepository interface {
	Messages(context.Context, string, string, string, int) (domain.MessagePage, error)
	SendMessage(context.Context, string, string, string, string) (domain.Message, error)
}

type MessageService struct {
	repository MessageRepository
}

func NewMessageService(repository MessageRepository) *MessageService {
	return &MessageService{repository: repository}
}

func (s *MessageService) History(ctx context.Context, userID, chatID, cursor string, limit int) (domain.MessagePage, error) {
	return s.repository.Messages(ctx, userID, chatID, cursor, limit)
}

func (s *MessageService) Send(ctx context.Context, userID, chatID, requestID, body string) (domain.Message, error) {
	return s.repository.SendMessage(ctx, userID, chatID, requestID, body)
}
