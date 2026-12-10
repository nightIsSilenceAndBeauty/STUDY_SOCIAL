package dto

import "fmt"

type RegisterRequest struct {
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type LoginRequest struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

func (request RegisterRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("Никнейм: %w", err)
	}
	if err := validateRequiredText("Имя", request.DisplayName, 80); err != nil {
		return err
	}
	return validatePassword(request.Password, true)
}

func (request LoginRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("Никнейм: %w", err)
	}
	return validatePassword(request.Password, false)
}
