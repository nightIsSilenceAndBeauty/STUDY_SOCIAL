package dto

import (
	"errors"
	"fmt"
)

type UserResponse struct {
	ID                string `json:"id"`
	Nickname          string `json:"nickname"`
	DisplayName       string `json:"display_name,omitempty"`
	About             string `json:"about,omitempty"`
	ProfileVisibility string `json:"profile_visibility,omitempty"`
}

type PublicUserResponse struct {
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name,omitempty"`
	About       string `json:"about,omitempty"`
}

type ProfilePatchRequest struct {
	DisplayName *string `json:"display_name"`
	About       *string `json:"about"`
	Visibility  *string `json:"profile_visibility"`
}

type UserLookupRequest struct {
	Nickname string
}

func (request UserLookupRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("nickname: %w", err)
	}
	return nil
}

func (request ProfilePatchRequest) Validate() error {
	if request.DisplayName == nil && request.About == nil && request.Visibility == nil {
		return errors.New("укажите хотя бы одно поле для изменения")
	}
	if request.DisplayName != nil {
		if err := validateRequiredText("display_name", *request.DisplayName, 80); err != nil {
			return err
		}
	}

	if request.About != nil {
		if err := validateOptionalText("about", *request.About, 500); err != nil {
			return err
		}
	}

	if request.Visibility != nil &&
		*request.Visibility != "public" &&
		*request.Visibility != "shared_groups" &&
		*request.Visibility != "private" {
		return fmt.Errorf("profile_visibility: допустимы значения public, shared_groups или private")
	}
	return nil
}
