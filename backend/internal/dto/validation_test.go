package dto

import (
	"strings"
	"testing"
)

func TestRegisterRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		wantErr bool
	}{
		{
			name:    "valid data",
			request: RegisterRequest{Nickname: "user_123", DisplayName: "Test User", Password: "password-123"},
		},
		{
			name:    "nickname is too short",
			request: RegisterRequest{Nickname: "ab", DisplayName: "Test User", Password: "password-123"},
			wantErr: true,
		},
		{
			name:    "nickname contains unsupported characters",
			request: RegisterRequest{Nickname: "user-name", DisplayName: "Test User", Password: "password-123"},
			wantErr: true,
		},
		{
			name:    "nickname has surrounding spaces",
			request: RegisterRequest{Nickname: " user ", DisplayName: "Test User", Password: "password-123"},
			wantErr: true,
		},
		{
			name:    "password is too short",
			request: RegisterRequest{Nickname: "user_123", DisplayName: "Test User", Password: "short"},
			wantErr: true,
		},
		{
			name:    "password exceeds bcrypt byte limit",
			request: RegisterRequest{Nickname: "user_123", DisplayName: "Test User", Password: strings.Repeat("a", 73)},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestLoginRequestValidationAllowsShortExistingPassword(t *testing.T) {
	request := LoginRequest{Nickname: "user_123", Password: "short"}

	if err := request.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want no error", err)
	}
}

func TestProfilePatchRequestValidation(t *testing.T) {
	validName := strings.Repeat("я", 80)
	tooLongName := strings.Repeat("я", 81)
	tooLongAbout := strings.Repeat("a", 501)
	invalidVisibility := "friends"
	publicVisibility := "public"
	emptyName := "  "

	tests := []struct {
		name    string
		request ProfilePatchRequest
		wantErr bool
	}{
		{name: "no fields", request: ProfilePatchRequest{}, wantErr: true},
		{name: "valid unicode display name", request: ProfilePatchRequest{DisplayName: &validName}},
		{name: "display name too long", request: ProfilePatchRequest{DisplayName: &tooLongName}, wantErr: true},
		{name: "blank display name", request: ProfilePatchRequest{DisplayName: &emptyName}, wantErr: true},
		{name: "about too long", request: ProfilePatchRequest{About: &tooLongAbout}, wantErr: true},
		{name: "unsupported visibility", request: ProfilePatchRequest{Visibility: &invalidVisibility}, wantErr: true},
		{name: "valid visibility", request: ProfilePatchRequest{Visibility: &publicVisibility}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestCreateGroupRequestValidation(t *testing.T) {
	validTitle := strings.Repeat("я", 120)
	tooLongTitle := strings.Repeat("я", 121)
	tooManyMembers := make([]string, 51)
	for index := range tooManyMembers {
		tooManyMembers[index] = "member_123"
	}

	tests := []struct {
		name    string
		request CreateGroupRequest
		wantErr bool
	}{
		{name: "valid unicode title", request: CreateGroupRequest{Title: validTitle}},
		{name: "title too long", request: CreateGroupRequest{Title: tooLongTitle}, wantErr: true},
		{name: "more than 50 members", request: CreateGroupRequest{Title: "Group", Members: tooManyMembers}, wantErr: true},
		{name: "invalid member nickname", request: CreateGroupRequest{Title: "Group", Members: []string{"bad-name"}}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestSendMessageRequestValidation(t *testing.T) {
	validRequestID := "ce3f0d7b-bf66-45a3-bacd-d728812f245e"
	invalidRequestID := "not-a-uuid"
	tooLongBody := strings.Repeat("я", 10001)
	blankBody := "  \n\t"

	tests := []struct {
		name    string
		request SendMessageRequest
		wantErr bool
	}{
		{name: "valid message", request: SendMessageRequest{ClientRequestID: validRequestID, Body: "hello"}},
		{name: "missing request ID", request: SendMessageRequest{Body: "hello"}, wantErr: true},
		{name: "invalid request ID", request: SendMessageRequest{ClientRequestID: invalidRequestID, Body: "hello"}, wantErr: true},
		{name: "blank body", request: SendMessageRequest{ClientRequestID: validRequestID, Body: blankBody}, wantErr: true},
		{name: "body too long", request: SendMessageRequest{ClientRequestID: validRequestID, Body: tooLongBody}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
