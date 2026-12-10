package dto

import (
	"errors"
	"fmt"
)

type ChatResponse struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	Title           string `json:"title"`
	OwnerID         string `json:"owner_id,omitempty"`
	PeerNickname    string `json:"peer_nickname,omitempty"`
	PeerDisplayName string `json:"peer_display_name,omitempty"`
	CreatedAt       string `json:"created_at"`
}

type DirectChatRequest struct {
	Nickname string `json:"nickname"`
}

type CreateGroupRequest struct {
	Title   string   `json:"title"`
	Members []string `json:"members,omitempty"`
}

type AddMemberRequest struct {
	Nickname string `json:"nickname"`
}

type ChatMemberResponse struct {
	UserID      string `json:"user_id"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name,omitempty"`
	Role        string `json:"role"`
	JoinedAt    string `json:"joined_at"`
}

func (request DirectChatRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("nickname: %w", err)
	}
	return nil
}

func (request CreateGroupRequest) Validate() error {
	if err := validateRequiredText("title", request.Title, 120); err != nil {
		return err
	}
	if len(request.Members) > 50 {
		return errors.New("members: допускается не более 50 участников за один запрос")
	}
	for index, nickname := range request.Members {
		if err := validateNickname(nickname); err != nil {
			return fmt.Errorf("members[%d]: %w", index, err)
		}
	}
	return nil
}

func (request AddMemberRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("nickname: %w", err)
	}
	return nil
}
