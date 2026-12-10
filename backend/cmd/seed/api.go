package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type apiClient struct {
	baseURL string
	origin  string
	http    *http.Client
}

type apiError struct {
	StatusCode int
	Code       string
	Message    string
}

func (err *apiError) Error() string {
	if err.Message == "" {
		return fmt.Sprintf("API вернул HTTP %d", err.StatusCode)
	}
	return fmt.Sprintf("API вернул HTTP %d (%s): %s", err.StatusCode, err.Code, err.Message)
}

func newAPIClient(baseURL, origin string) (*apiClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("создание cookie jar: %w", err)
	}

	return &apiClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		origin:  origin,
		http: &http.Client{
			Jar:     jar,
			Timeout: 15 * time.Second,
		},
	}, nil
}

func checkHealth(ctx context.Context, baseURL string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/health", nil)
	if err != nil {
		return fmt.Errorf("создание запроса: %w", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("GET /health: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("GET /health вернул HTTP %d", response.StatusCode)
	}
	return nil
}

func checkPreflight(ctx context.Context, baseURL, origin string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodOptions, strings.TrimRight(baseURL, "/")+"/api/v1/auth/login", nil)
	if err != nil {
		return fmt.Errorf("создание OPTIONS-запроса: %w", err)
	}
	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	request.Header.Set("Access-Control-Request-Headers", "Content-Type")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("OPTIONS /api/v1/auth/login: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("OPTIONS /api/v1/auth/login вернул HTTP %d", response.StatusCode)
	}
	return nil
}

func (client *apiClient) do(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return fmt.Errorf("кодирование запроса: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("создание HTTP-запроса: %w", err)
	}
	request.Header.Set("Origin", client.origin)
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := client.http.Do(request)
	if err != nil {
		return fmt.Errorf("HTTP-запрос %s %s: %w", method, path, err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		var envelope struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&envelope)
		return &apiError{
			StatusCode: response.StatusCode,
			Code:       envelope.Error.Code,
			Message:    envelope.Error.Message,
		}
	}

	if output == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(output); err != nil {
		return fmt.Errorf("декодирование ответа %s %s: %w", method, path, err)
	}
	return nil
}

func (client *apiClient) updateProfile(ctx context.Context, fixture userFixture, visibility string) error {
	return client.do(ctx, "PATCH", "/api/v1/me/profile", profileRequest{
		DisplayName: fixture.DisplayName,
		About:       fixture.About,
		Visibility:  visibility,
	}, nil)
}

func (client *apiClient) listChats(ctx context.Context) ([]chatResponse, error) {
	var chats []chatResponse
	if err := client.do(ctx, "GET", "/api/v1/chats", nil, &chats); err != nil {
		return nil, err
	}
	return chats, nil
}

func (client *apiClient) listMembers(ctx context.Context, chatID string) ([]memberResponse, error) {
	var members []memberResponse
	if err := client.do(ctx, "GET", "/api/v1/chats/"+url.PathEscape(chatID)+"/members", nil, &members); err != nil {
		return nil, err
	}
	return members, nil
}

func (client *apiClient) addMember(ctx context.Context, chatID, nickname string) error {
	return client.do(ctx, "POST", "/api/v1/chats/"+url.PathEscape(chatID)+"/members", addMemberRequest{
		Nickname: nickname,
	}, nil)
}

func (client *apiClient) openDirect(ctx context.Context, nickname string) (chatResponse, error) {
	var chat chatResponse
	err := client.do(ctx, "POST", "/api/v1/chats/direct", directChatRequest{Nickname: nickname}, &chat)
	return chat, err
}

func (client *apiClient) sendMessage(ctx context.Context, chatID, requestID, body string) error {
	return client.do(ctx, "POST", "/api/v1/chats/"+url.PathEscape(chatID)+"/messages", sendMessageRequest{
		ClientRequestID: requestID,
		Body:            body,
	}, nil)
}

func (client *apiClient) me(ctx context.Context) (userResponse, error) {
	var user userResponse
	err := client.do(ctx, "GET", "/api/v1/me", nil, &user)
	return user, err
}

func (client *apiClient) login(ctx context.Context, nickname, password string) error {
	return client.do(ctx, "POST", "/api/v1/auth/login", loginRequest{
		Nickname: nickname,
		Password: password,
	}, nil)
}

func (client *apiClient) logout(ctx context.Context) error {
	return client.do(ctx, "POST", "/api/v1/auth/logout", nil, nil)
}

func (client *apiClient) findUser(ctx context.Context, nickname string) (userResponse, error) {
	var user userResponse
	err := client.do(ctx, "GET", "/api/v1/users/by-nickname/"+url.PathEscape(nickname), nil, &user)
	return user, err
}

func (client *apiClient) removeMember(ctx context.Context, chatID, userID string) error {
	path := "/api/v1/chats/" + url.PathEscape(chatID) + "/members/" + url.PathEscape(userID)
	return client.do(ctx, "DELETE", path, nil, nil)
}

func (client *apiClient) listMessages(ctx context.Context, chatID string) (messagePageResponse, error) {
	var page messagePageResponse
	path := "/api/v1/chats/" + url.PathEscape(chatID) + "/messages?limit=100"
	err := client.do(ctx, "GET", path, nil, &page)
	return page, err
}

func checkEvents(ctx context.Context, client *apiClient) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/api/v1/events", nil)
	if err != nil {
		return fmt.Errorf("создание запроса: %w", err)
	}
	request.Header.Set("Origin", client.origin)

	response, err := client.http.Do(request)
	if err != nil {
		return fmt.Errorf("GET /api/v1/events: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("GET /api/v1/events вернул HTTP %d", response.StatusCode)
	}
	if !strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		return fmt.Errorf("GET /api/v1/events вернул Content-Type %q", response.Header.Get("Content-Type"))
	}
	return nil
}

type registerRequest struct {
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type loginRequest struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

type profileRequest struct {
	DisplayName string `json:"display_name"`
	About       string `json:"about"`
	Visibility  string `json:"profile_visibility"`
}

type createGroupRequest struct {
	Title   string   `json:"title"`
	Members []string `json:"members"`
}

type addMemberRequest struct {
	Nickname string `json:"nickname"`
}

type directChatRequest struct {
	Nickname string `json:"nickname"`
}

type sendMessageRequest struct {
	ClientRequestID string `json:"client_request_id"`
	Body            string `json:"body"`
}

type chatResponse struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

type memberResponse struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

type userResponse struct {
	ID                string `json:"id"`
	Nickname          string `json:"nickname"`
	DisplayName       string `json:"display_name"`
	ProfileVisibility string `json:"profile_visibility"`
}

type messagePageResponse struct {
	Items []struct {
		ID string `json:"id"`
	} `json:"items"`
	NextCursor string `json:"next_cursor"`
}
