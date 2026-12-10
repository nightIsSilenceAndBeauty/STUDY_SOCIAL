package service

import (
	"context"

	"study-social/backend/internal/domain"
)

type ProfileRepository interface {
	UserByID(context.Context, string) (domain.User, error)
	UpdateProfile(context.Context, string, *string, *string, *string) (domain.User, error)
	VisibleUser(context.Context, string, string) (domain.User, error)
	PublicUser(context.Context, string) (domain.User, error)
}

type ProfileService struct {
	repository ProfileRepository
}

func NewProfileService(repository ProfileRepository) *ProfileService {
	return &ProfileService{repository: repository}
}

func (s *ProfileService) GetOwn(ctx context.Context, userID string) (domain.User, error) {
	return s.repository.UserByID(ctx, userID)
}

func (s *ProfileService) Update(ctx context.Context, userID string, displayName, about, visibility *string) (domain.User, error) {
	return s.repository.UpdateProfile(ctx, userID, displayName, about, visibility)
}

func (s *ProfileService) FindByNickname(ctx context.Context, viewerID, nickname string) (domain.User, error) {
	return s.repository.VisibleUser(ctx, viewerID, nickname)
}

func (s *ProfileService) FindPublicByNickname(ctx context.Context, nickname string) (domain.User, error) {
	return s.repository.PublicUser(ctx, nickname)
}
