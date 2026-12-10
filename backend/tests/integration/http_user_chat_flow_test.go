package integration

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"study-social/backend/internal/config"
	httptransport "study-social/backend/internal/transport/http"
)

func TestHTTPAPIUserChatAndAuthorizationFlow(t *testing.T) {
	flow := newUserChatHTTPFlow(t)
	if !t.Run("authentication", flow.authenticate) {
		return
	}
	if !t.Run("profile", flow.updateProfile) {
		return
	}
	if !t.Run("create_group", flow.createGroup) {
		return
	}
	if !t.Run("group_members", flow.manageMembers) {
		return
	}
	if !t.Run("messages", flow.exchangeMessages) {
		return
	}
	t.Run("logout_and_revoked_membership", flow.revokeMember)
}

type userChatHTTPFlow struct {
	handler  http.Handler
	owner    *apiTestClient
	member   *apiTestClient
	outsider *apiTestClient
	ownerID  string
	memberID string
	groupID  string
}

func newUserChatHTTPFlow(t *testing.T) *userChatHTTPFlow {
	t.Helper()

	repositories := newTestRepositories(t)
	server := httptransport.New(config.Config{
		CookieName:    "study_session",
		AllowedOrigin: testOrigin,
	}, repositories, slog.New(slog.NewTextHandler(io.Discard, nil)))

	return &userChatHTTPFlow{
		handler:  server.Handler(),
		owner:    newAPIClient(server.Handler()),
		member:   newAPIClient(server.Handler()),
		outsider: newAPIClient(server.Handler()),
	}
}

func (flow *userChatHTTPFlow) authenticate(t *testing.T) {
	unauthorized := flow.owner.request(t, http.MethodGet, "/api/v1/me", nil)
	assertHTTPStatus(t, unauthorized, http.StatusUnauthorized)
	assertAPIError(t, unauthorized, "unauthorized", "authentication required")

	invalidRegistration := flow.owner.request(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"nickname":     "ab",
		"display_name": "Test User",
		"password":     "short",
	})
	assertHTTPStatus(t, invalidRegistration, http.StatusBadRequest)
	assertAPIError(t, invalidRegistration, "validation_error", "Никнейм")

	flow.ownerID = registerAPIUser(t, flow.owner, "api_owner")
	flow.memberID = registerAPIUser(t, flow.member, "api_member")
	registerAPIUser(t, flow.outsider, "api_outsider")
	setAPIUserVisibility(t, flow.member, "public")
	setAPIUserVisibility(t, flow.outsider, "public")

	duplicate := flow.owner.request(t, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"nickname":     "API_OWNER",
		"display_name": "API Owner",
		"password":     "ValidPassword1!",
	})
	assertHTTPStatus(t, duplicate, http.StatusConflict)
	assertAPIError(t, duplicate, "conflict", "resource conflicts")

	wrongPassword := flow.owner.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"nickname": "api_owner",
		"password": "wrong-password",
	})
	assertHTTPStatus(t, wrongPassword, http.StatusUnauthorized)

	login := flow.owner.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"nickname": "api_owner",
		"password": "ValidPassword1!",
	})
	assertHTTPStatus(t, login, http.StatusOK)
	if flow.owner.cookie == nil || !flow.owner.cookie.HttpOnly {
		t.Fatal("login response did not set an HttpOnly session cookie")
	}
	if got := login.Header().Get("Access-Control-Allow-Origin"); got != testOrigin {
		t.Fatalf("CORS allow-origin = %q, want %q", got, testOrigin)
	}

	me := flow.owner.request(t, http.MethodGet, "/api/v1/me", nil)
	assertHTTPStatus(t, me, http.StatusOK)
	if got := responseString(t, me, "id"); got != flow.ownerID {
		t.Fatalf("/me id = %q, want %q", got, flow.ownerID)
	}
}

func (flow *userChatHTTPFlow) updateProfile(t *testing.T) {
	profile := flow.owner.request(t, http.MethodPatch, "/api/v1/me/profile", map[string]string{
		"display_name":       "API Owner",
		"profile_visibility": "private",
	})
	assertHTTPStatus(t, profile, http.StatusOK)
	if got := responseString(t, profile, "display_name"); got != "API Owner" {
		t.Fatalf("updated display_name = %q, want %q", got, "API Owner")
	}

	invalidProfile := flow.owner.request(t, http.MethodPatch, "/api/v1/me/profile", map[string]string{
		"profile_visibility": "secret",
	})
	assertHTTPStatus(t, invalidProfile, http.StatusBadRequest)
	assertAPIError(t, invalidProfile, "validation_error", "profile_visibility")

	publicProfileClient := newAPIClient(flow.handler)
	publicProfile := publicProfileClient.request(t, http.MethodGet, "/api/v1/public/users/api_member", nil)
	assertHTTPStatus(t, publicProfile, http.StatusOK)
	if got := responseString(t, publicProfile, "nickname"); got != "api_member" {
		t.Fatalf("public profile nickname = %q, want %q", got, "api_member")
	}
	if publicProfileClient.cookie != nil {
		t.Fatal("public profile endpoint unexpectedly set an authentication cookie")
	}
	var publicPayload map[string]any
	if err := json.Unmarshal(publicProfile.Body.Bytes(), &publicPayload); err != nil {
		t.Fatalf("decode public profile: %v", err)
	}
	for _, privateField := range []string{"id", "profile_visibility"} {
		if _, exists := publicPayload[privateField]; exists {
			t.Errorf("public profile response must not expose %q", privateField)
		}
	}

	privateProfile := publicProfileClient.request(t, http.MethodGet, "/api/v1/public/users/api_owner", nil)
	assertHTTPStatus(t, privateProfile, http.StatusNotFound)
	assertAPIError(t, privateProfile, "not_found", "resource not found")

	invalidNickname := publicProfileClient.request(t, http.MethodGet, "/api/v1/public/users/bad-name", nil)
	assertHTTPStatus(t, invalidNickname, http.StatusBadRequest)
	assertAPIError(t, invalidNickname, "validation_error", "nickname")
}

func (flow *userChatHTTPFlow) createGroup(t *testing.T) {
	group := flow.owner.request(t, http.MethodPost, "/api/v1/chats/groups", map[string]any{
		"title": "API test group",
	})
	assertHTTPStatus(t, group, http.StatusCreated)
	flow.groupID = responseString(t, group, "id")
}

func (flow *userChatHTTPFlow) manageMembers(t *testing.T) {
	deniedAdd := flow.member.request(t, http.MethodPost, "/api/v1/chats/"+flow.groupID+"/members", map[string]string{
		"nickname": "api_outsider",
	})
	assertHTTPStatus(t, deniedAdd, http.StatusForbidden)
	assertAPIError(t, deniedAdd, "forbidden", "operation is not allowed")

	addMember := flow.owner.request(t, http.MethodPost, "/api/v1/chats/"+flow.groupID+"/members", map[string]string{
		"nickname": "api_member",
	})
	assertHTTPStatus(t, addMember, http.StatusNoContent)

	roster := getGroupMembers(t, flow.owner, flow.groupID)
	if len(roster) != 2 || roster[0].UserID != flow.ownerID || roster[0].Role != "owner" ||
		roster[1].UserID != flow.memberID || roster[1].Nickname != "api_member" || roster[1].Role != "member" || roster[1].JoinedAt == "" {
		t.Fatalf("group members = %+v, want owner and active member", roster)
	}

	outsiderMembers := flow.outsider.request(t, http.MethodGet, groupMembersPath(flow.groupID), nil)
	assertHTTPStatus(t, outsiderMembers, http.StatusForbidden)
	assertAPIError(t, outsiderMembers, "forbidden", "operation is not allowed")

	unauthenticatedMembers := newAPIClient(flow.handler).request(t, http.MethodGet, groupMembersPath(flow.groupID), nil)
	assertHTTPStatus(t, unauthenticatedMembers, http.StatusUnauthorized)
}

func (flow *userChatHTTPFlow) exchangeMessages(t *testing.T) {
	send := flow.owner.request(t, http.MethodPost, "/api/v1/chats/"+flow.groupID+"/messages", map[string]string{
		"client_request_id": "52cc6f26-d238-4997-bd8e-13f58392637c",
		"body":              "hello from HTTP",
	})
	assertHTTPStatus(t, send, http.StatusCreated)
	if got := responseString(t, send, "body"); got != "hello from HTTP" {
		t.Fatalf("sent message body = %q, want %q", got, "hello from HTTP")
	}

	history := flow.member.request(t, http.MethodGet, "/api/v1/chats/"+flow.groupID+"/messages", nil)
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

	outsiderHistory := flow.outsider.request(t, http.MethodGet, "/api/v1/chats/"+flow.groupID+"/messages", nil)
	assertHTTPStatus(t, outsiderHistory, http.StatusForbidden)
}

func (flow *userChatHTTPFlow) revokeMember(t *testing.T) {
	logout := flow.member.request(t, http.MethodPost, "/api/v1/auth/logout", nil)
	assertHTTPStatus(t, logout, http.StatusNoContent)
	if flow.member.cookie != nil {
		t.Fatal("logout response did not clear the session cookie")
	}
	memberMe := flow.member.request(t, http.MethodGet, "/api/v1/me", nil)
	assertHTTPStatus(t, memberMe, http.StatusUnauthorized)

	memberLogin := flow.member.request(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"nickname": "api_member",
		"password": "ValidPassword1!",
	})
	assertHTTPStatus(t, memberLogin, http.StatusOK)
	removeMember := flow.owner.request(t, http.MethodDelete, "/api/v1/chats/"+flow.groupID+"/members/"+flow.memberID, nil)
	assertHTTPStatus(t, removeMember, http.StatusNoContent)

	activeMembers := getGroupMembers(t, flow.owner, flow.groupID)
	if len(activeMembers) != 1 || activeMembers[0].UserID != flow.ownerID {
		t.Fatalf("group members after removal = %+v, want only owner", activeMembers)
	}

	removedHistory := flow.member.request(t, http.MethodGet, "/api/v1/chats/"+flow.groupID+"/messages", nil)
	assertHTTPStatus(t, removedHistory, http.StatusForbidden)
	removedSend := flow.member.request(t, http.MethodPost, "/api/v1/chats/"+flow.groupID+"/messages", map[string]string{
		"client_request_id": "d8e5b4aa-5372-476c-a2db-5f6ad37dfe3d",
		"body":              "should be rejected",
	})
	assertHTTPStatus(t, removedSend, http.StatusForbidden)
}

type groupMemberResponse struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

func getGroupMembers(t *testing.T, client *apiTestClient, groupID string) []groupMemberResponse {
	t.Helper()
	response := client.request(t, http.MethodGet, groupMembersPath(groupID), nil)
	assertHTTPStatus(t, response, http.StatusOK)

	var members []groupMemberResponse
	if err := json.Unmarshal(response.Body.Bytes(), &members); err != nil {
		t.Fatalf("decode group members: %v", err)
	}
	return members
}

func groupMembersPath(groupID string) string {
	return "/api/v1/chats/" + groupID + "/members"
}
