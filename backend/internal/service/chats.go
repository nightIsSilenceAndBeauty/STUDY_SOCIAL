package service

import (
	"context"

	"study-social/backend/internal/domain"
)

type ChatRepository interface {
	ListChats(context.Context, string) ([]domain.Chat, error)
	ListMembers(context.Context, string, string) ([]domain.ChatMember, error)
	Direct(context.Context, string, string) (domain.Chat, error)
	CreateGroup(context.Context, string, string, []string) (domain.Chat, error)
	AddMember(context.Context, string, string, string) error
	RemoveMember(context.Context, string, string, string) error
	ChatRecipients(context.Context, string) ([]string, error)
	UserIDByNickname(context.Context, string) (string, error)
	IsActiveMember(context.Context, string, string) (bool, error)
}

type ChatService struct {
	repository ChatRepository
}

func NewChatService(repository ChatRepository) *ChatService {
	return &ChatService{repository: repository}
}

func (s *ChatService) List(ctx context.Context, userID string) ([]domain.Chat, error) {
	return s.repository.ListChats(ctx, userID)
}

func (s *ChatService) ListMembers(ctx context.Context, userID, chatID string) ([]domain.ChatMember, error) {
	return s.repository.ListMembers(ctx, userID, chatID)
}

func (s *ChatService) OpenDirect(ctx context.Context, userID, nickname string) (domain.Chat, error) {
	return s.repository.Direct(ctx, userID, nickname)
}

func (s *ChatService) CreateGroup(ctx context.Context, ownerID, title string, members []string) (domain.Chat, error) {
	return s.repository.CreateGroup(ctx, ownerID, title, members)
}

func (s *ChatService) AddMember(ctx context.Context, ownerID, chatID, nickname string) error {
	return s.repository.AddMember(ctx, ownerID, chatID, nickname)
}

func (s *ChatService) RemoveMember(ctx context.Context, ownerID, chatID, userID string) error {
	return s.repository.RemoveMember(ctx, ownerID, chatID, userID)
}

func (s *ChatService) Recipients(ctx context.Context, chatID string) ([]string, error) {
	return s.repository.ChatRecipients(ctx, chatID)
}

func (s *ChatService) UserIDByNickname(ctx context.Context, nickname string) (string, error) {
	return s.repository.UserIDByNickname(ctx, nickname)
}

func (s *ChatService) IsActiveMember(ctx context.Context, userID, chatID string) (bool, error) {
	return s.repository.IsActiveMember(ctx, userID, chatID)
}
