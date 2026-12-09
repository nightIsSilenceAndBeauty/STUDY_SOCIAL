package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"study-social/backend/internal/config"
	httptransport "study-social/backend/internal/transport/http"
)

const testOrigin = "http://localhost:5173"

func TestHTTPAPIUserChatAndAuthorizationFlow(t *testing.T) {
	repositories := newTestRepositories(t)
	server := httptransport.New(config.Config{
		CookieName:    "study_session",
		AllowedOrigin: testOrigin,
	}, repositories, slog.New(slog.NewTextHandler(io.Discard, nil)))

	owner := newAPIClient(server.Handler())
	member := newAPIClient(server.Handler())
	outsider := newAPIClient(server.Handler())

	var ownerID, memberID, groupID string
	if !t.Run("authentication", func(t *testing.T) {
		unauthorized := owner.request(t, http.MethodGet, "/api/v1/me", nil)
		assertHTTPStatus(t, unauthorized, http.StatusUnauthorized)
		assertAPIError(t, unauthorized, "unauthorized", "authentication required")

		invalidRegistration := owner.request(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
			"nickname": "ab",
			"password": "short",
		})
		assertHTTPStatus(t, invalidRegistration, http.StatusBadRequest)
		assertAPIError(t, invalidRegistration, "validation_error", "nickname")

		ownerID = registerAPIUser(t, owner, "api_owner")
		memberID = registerAPIUser(t, member, "api_member")
		registerAPIUser(t, outsider, "api_outsider")

		duplicate := owner.request(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
			"nickname": "API_OWNER",
			"password": "valid-password",
		})
		assertHTTPStatus(t, duplicate, http.StatusConflict)
		assertAPIError(t, duplicate, "conflict", "resource conflicts")

		wrongPassword := owner.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"nickname": "api_owner",
			"password": "wrong-password",
		})
		assertHTTPStatus(t, wrongPassword, http.StatusUnauthorized)

		login := owner.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"nickname": "api_owner",
			"password": "valid-password",
		})
		assertHTTPStatus(t, login, http.StatusOK)
		if owner.cookie == nil || !owner.cookie.HttpOnly {
			t.Fatal("login response did not set an HttpOnly session cookie")
		}
		if got := login.Header().Get("Access-Control-Allow-Origin"); got != testOrigin {
			t.Fatalf("CORS allow-origin = %q, want %q", got, testOrigin)
		}

		me := owner.request(t, http.MethodGet, "/api/v1/me", nil)
		assertHTTPStatus(t, me, http.StatusOK)
		if got := responseString(t, me, "id"); got != ownerID {
			t.Fatalf("/me id = %q, want %q", got, ownerID)
		}
	}) {
		return
	}

	if !t.Run("profile", func(t *testing.T) {
		profile := owner.request(t, http.MethodPatch, "/api/v1/me/profile", map[string]string{
			"display_name":       "API Owner",
			"profile_visibility": "private",
		})
		assertHTTPStatus(t, profile, http.StatusOK)
		if got := responseString(t, profile, "display_name"); got != "API Owner" {
			t.Fatalf("updated display_name = %q, want %q", got, "API Owner")
		}

		invalidProfile := owner.request(t, http.MethodPatch, "/api/v1/me/profile", map[string]string{
			"profile_visibility": "secret",
		})
		assertHTTPStatus(t, invalidProfile, http.StatusBadRequest)
		assertAPIError(t, invalidProfile, "validation_error", "profile_visibility")
	}) {
		return
	}

	if !t.Run("group_membership_and_messages", func(t *testing.T) {
		group := owner.request(t, http.MethodPost, "/api/v1/chats/groups", map[string]any{
			"title": "API test group",
		})
		assertHTTPStatus(t, group, http.StatusCreated)
		groupID = responseString(t, group, "id")

		deniedAdd := member.request(t, http.MethodPost, "/api/v1/chats/"+groupID+"/members", map[string]string{
			"nickname": "api_outsider",
		})
		assertHTTPStatus(t, deniedAdd, http.StatusForbidden)
		assertAPIError(t, deniedAdd, "forbidden", "operation is not allowed")

		addMember := owner.request(t, http.MethodPost, "/api/v1/chats/"+groupID+"/members", map[string]string{
			"nickname": "api_member",
		})
		assertHTTPStatus(t, addMember, http.StatusNoContent)

		send := owner.request(t, http.MethodPost, "/api/v1/chats/"+groupID+"/messages", map[string]string{
			"client_request_id": "52cc6f26-d238-4997-bd8e-13f58392637c",
			"body":              "hello from HTTP",
		})
		assertHTTPStatus(t, send, http.StatusCreated)
		if got := responseString(t, send, "body"); got != "hello from HTTP" {
			t.Fatalf("sent message body = %q, want %q", got, "hello from HTTP")
		}

		history := member.request(t, http.MethodGet, "/api/v1/chats/"+groupID+"/messages", nil)
		assertHTTPStatus(t, history, http.StatusOK)
		var page struct {
			Items []struct {
				Body string `json:"body"`
			} `json:"items"`
		}
		if err := json.Unmarshal(history.Body.Bytes(), &page); err != nil {
			t.Fatalf("decode message history: %v", err)
		}
		if len(page.Items) != 1 || page.Items[0].Body != "hello from HTTP" {
			t.Fatalf("message history = %+v, want the sent message", page.Items)
		}

		outsiderHistory := outsider.request(t, http.MethodGet, "/api/v1/chats/"+groupID+"/messages", nil)
		assertHTTPStatus(t, outsiderHistory, http.StatusForbidden)
	}) {
		return
	}

	t.Run("logout_and_revoked_membership", func(t *testing.T) {
		logout := member.request(t, http.MethodPost, "/api/v1/auth/logout", nil)
		assertHTTPStatus(t, logout, http.StatusNoContent)
		if member.cookie != nil {
			t.Fatal("logout response did not clear the session cookie")
		}
		memberMe := member.request(t, http.MethodGet, "/api/v1/me", nil)
		assertHTTPStatus(t, memberMe, http.StatusUnauthorized)

		memberLogin := member.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"nickname": "api_member",
			"password": "valid-password",
		})
		assertHTTPStatus(t, memberLogin, http.StatusOK)
		removeMember := owner.request(t, http.MethodDelete, "/api/v1/chats/"+groupID+"/members/"+memberID, nil)
		assertHTTPStatus(t, removeMember, http.StatusNoContent)

		removedHistory := member.request(t, http.MethodGet, "/api/v1/chats/"+groupID+"/messages", nil)
		assertHTTPStatus(t, removedHistory, http.StatusForbidden)
		removedSend := member.request(t, http.MethodPost, "/api/v1/chats/"+groupID+"/messages", map[string]string{
			"client_request_id": "d8e5b4aa-5372-476c-a2db-5f6ad37dfe3d",
			"body":              "should be rejected",
		})
		assertHTTPStatus(t, removedSend, http.StatusForbidden)
	})
}

func TestHTTPAPIRejectsMissingAndUntrustedOrigins(t *testing.T) {
	server := httptransport.New(config.Config{
		CookieName:    "study_session",
		AllowedOrigin: testOrigin,
	}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	for _, origin := range []string{"", "https://untrusted.example"} {
		t.Run("origin="+origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"nickname":"origin_user","password":"valid-password"}`))
			req.Header.Set("Content-Type", "application/json")
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			recorder := httptest.NewRecorder()
			server.Handler().ServeHTTP(recorder, req)
			assertHTTPStatus(t, recorder, http.StatusForbidden)
			assertAPIError(t, recorder, "forbidden", "origin")
		})
	}
}

type apiTestClient struct {
	handler http.Handler
	cookie  *http.Cookie
}

func newAPIClient(handler http.Handler) *apiTestClient {
	return &apiTestClient{handler: handler}
}

func (client *apiTestClient) request(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode %s request: %v", path, err)
		}
		requestBody = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, requestBody)
	request.Header.Set("Origin", testOrigin)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if client.cookie != nil {
		request.AddCookie(client.cookie)
	}

	recorder := httptest.NewRecorder()
	client.handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			client.cookie = nil
		} else {
			client.cookie = cookie
		}
	}
	return recorder
}

func registerAPIUser(t *testing.T, client *apiTestClient, nickname string) string {
	t.Helper()

	response := client.request(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"nickname": nickname,
		"password": "valid-password",
	})
	assertHTTPStatus(t, response, http.StatusCreated)
	if client.cookie == nil || !client.cookie.HttpOnly {
		t.Fatal("registration response did not set an HttpOnly session cookie")
	}
	return responseString(t, response, "id")
}

func assertHTTPStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("HTTP status = %d, want %d; body: %s", response.Code, want, response.Body.String())
	}
}

func assertAPIError(t *testing.T, response *httptest.ResponseRecorder, wantCode, messagePart string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode error response: %v; body: %s", err, response.Body.String())
	}
	if payload.Error.Code != wantCode {
		t.Errorf("error code = %q, want %q", payload.Error.Code, wantCode)
	}
	if !strings.Contains(payload.Error.Message, messagePart) {
		t.Errorf("error message %q does not contain %q", payload.Error.Message, messagePart)
	}
}

func responseString(t *testing.T, response *httptest.ResponseRecorder, key string) string {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, response.Body.String())
	}
	value, ok := payload[key].(string)
	if !ok {
		t.Fatalf("response field %q = %#v, want string", key, payload[key])
	}
	return value
}
