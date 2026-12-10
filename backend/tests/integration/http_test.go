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

func TestHTTPAPIRejectsMissingAndUntrustedOrigins(t *testing.T) {
	server := httptransport.New(config.Config{
		CookieName:    "study_session",
		AllowedOrigin: testOrigin,
	}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	for _, origin := range []string{"", "https://untrusted.example"} {
		t.Run("origin="+origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"nickname":"origin_user","display_name":"Origin User","password":"valid-password"}`))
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
		"nickname":     nickname,
		"display_name": "Test User",
		"password":     "ValidPassword1!",
	})
	assertHTTPStatus(t, response, http.StatusCreated)
	if client.cookie == nil || !client.cookie.HttpOnly {
		t.Fatal("registration response did not set an HttpOnly session cookie")
	}
	return responseString(t, response, "id")
}

func setAPIUserVisibility(t *testing.T, client *apiTestClient, visibility string) {
	t.Helper()
	response := client.request(t, http.MethodPatch, "/api/v1/me/profile", map[string]string{
		"profile_visibility": visibility,
	})
	assertHTTPStatus(t, response, http.StatusOK)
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
