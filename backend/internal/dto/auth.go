package dto

import "fmt"

type RegisterRequest struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

func (request RegisterRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("nickname: %w", err)
	}
	return validatePassword(request.Password, true)
}

func (request LoginRequest) Validate() error {
	if err := validateNickname(request.Nickname); err != nil {
		return fmt.Errorf("nickname: %w", err)
	}
	return validatePassword(request.Password, false)
}
