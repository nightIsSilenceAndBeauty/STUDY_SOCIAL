package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"
)

const (
	defaultBaseURL = "http://127.0.0.1:8080"
	demoPassword   = "StudySocialDemo!2026"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := seed(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось подготовить демо-данные:", err)
		os.Exit(1)
	}
}

func seed(ctx context.Context) error {
	baseURL := envOrDefault("STUDY_SOCIAL_SEED_BASE_URL", defaultBaseURL)
	parsedURL, err := url.Parse(baseURL)
	if err != nil || parsedURL.Hostname() == "" {
		return fmt.Errorf("STUDY_SOCIAL_SEED_BASE_URL должен быть корректным URL")
	}
	if !isLoopback(parsedURL.Hostname()) {
		return fmt.Errorf("генератор разрешено запускать только для localhost или loopback-адреса")
	}

	origin := envOrDefault(
		"STUDY_SOCIAL_SEED_ORIGIN",
		envOrDefault("STUDY_SOCIAL_ALLOWED_ORIGIN", "http://localhost:5173"),
	)
	if _, err := url.ParseRequestURI(origin); err != nil {
		return fmt.Errorf("STUDY_SOCIAL_SEED_ORIGIN должен быть корректным URL")
	}

	if err := checkHealth(ctx, baseURL); err != nil {
		return fmt.Errorf("проверка backend: %w", err)
	}
	if err := checkPreflight(ctx, baseURL, origin); err != nil {
		return fmt.Errorf("проверка CORS preflight: %w", err)
	}

	users, err := ensureUsers(ctx, baseURL, origin)
	if err != nil {
		return err
	}
	for _, fixture := range demoUsers {
		if _, err := users[fixture.Nickname].me(ctx); err != nil {
			return fmt.Errorf("получение текущего пользователя @%s: %w", fixture.Nickname, err)
		}
		if err := users[fixture.Nickname].updateProfile(ctx, fixture, "public"); err != nil {
			return fmt.Errorf("подготовка профиля @%s: %w", fixture.Nickname, err)
		}
	}

	groupIDs := make(map[string]string, len(demoGroups))
	for _, fixture := range demoGroups {
		groupID, err := ensureGroup(ctx, users[fixture.Owner], fixture)
		if err != nil {
			return err
		}
		groupIDs[fixture.Key] = groupID
	}

	directChatIDs := make(map[string]string, len(demoDirectChats))
	for _, fixture := range demoDirectChats {
		chat, err := users[fixture.Owner].openDirect(ctx, fixture.Peer)
		if err != nil {
			return fmt.Errorf("личный диалог %s: %w", fixture.Key, err)
		}
		directChatIDs[fixture.Key] = chat.ID
	}

	if err := exerciseTemporaryMembership(ctx, users, groupIDs["go"]); err != nil {
		return err
	}
	if err := seedMessages(ctx, users, groupIDs, directChatIDs); err != nil {
		return err
	}

	for _, fixture := range demoUsers {
		if err := users[fixture.Nickname].updateProfile(ctx, fixture, fixture.Visibility); err != nil {
			return fmt.Errorf("настройка видимости @%s: %w", fixture.Nickname, err)
		}
	}
	if err := checkProfileVisibility(ctx, users); err != nil {
		return err
	}
	if err := checkHistories(ctx, users, groupIDs, directChatIDs); err != nil {
		return err
	}
	if err := checkEvents(ctx, users[demoOwner.Nickname]); err != nil {
		return fmt.Errorf("проверка SSE: %w", err)
	}
	if err := exerciseSessionEndpoints(ctx, users); err != nil {
		return err
	}

	fmt.Printf("\nДемо-данные готовы. Frontend: %s\n", origin)
	fmt.Printf("Аккаунтов: %d, групп: %d, личных диалогов: %d, сообщений: %d\n",
		len(demoUsers), len(demoGroups), len(demoDirectChats), len(demoMessages)+1)
	fmt.Printf("Демонстрационный пароль для всех аккаунтов: %s\n", demoPassword)
	fmt.Println("Повторный запуск переиспользует аккаунты и чаты, не дублируя сообщения.")
	return nil
}

func ensureUsers(ctx context.Context, baseURL, origin string) (map[string]*apiClient, error) {
	users := make(map[string]*apiClient, len(demoUsers))
	for _, fixture := range demoUsers {
		client, err := newAPIClient(baseURL, origin)
		if err != nil {
			return nil, err
		}
		if err := ensureAccount(ctx, client, fixture); err != nil {
			return nil, fmt.Errorf("аккаунт @%s: %w", fixture.Nickname, err)
		}
		users[fixture.Nickname] = client
		fmt.Printf("Аккаунт @%s готов\n", fixture.Nickname)
	}
	return users, nil
}

func ensureAccount(ctx context.Context, client *apiClient, fixture userFixture) error {
	register := registerRequest{
		Nickname:    fixture.Nickname,
		DisplayName: fixture.DisplayName,
		Password:    demoPassword,
	}

	err := client.do(ctx, "POST", "/api/v1/auth/register", register, nil)
	if err == nil {
		return nil
	}

	var apiErr *apiError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 409 {
		return err
	}

	return client.login(ctx, fixture.Nickname, demoPassword)
}

func ensureGroup(ctx context.Context, owner *apiClient, fixture groupFixture) (string, error) {
	chats, err := owner.listChats(ctx)
	if err != nil {
		return "", fmt.Errorf("получение списка чатов @%s: %w", fixture.Owner, err)
	}

	var groupID string
	for _, chat := range chats {
		if chat.Kind == "group" && chat.Title == fixture.Title {
			groupID = chat.ID
			break
		}
	}

	if groupID == "" {
		var group chatResponse
		if err := owner.do(ctx, "POST", "/api/v1/chats/groups", createGroupRequest{
			Title:   fixture.Title,
			Members: fixture.Members,
		}, &group); err != nil {
			return "", fmt.Errorf("создание группы %q: %w", fixture.Title, err)
		}
		groupID = group.ID
	} else if err := ensureMembers(ctx, owner, groupID, fixture.Members); err != nil {
		return "", fmt.Errorf("участники группы %q: %w", fixture.Title, err)
	}

	return groupID, nil
}

func ensureMembers(ctx context.Context, owner *apiClient, groupID string, desired []string) error {
	knownMembers, err := owner.listMembers(ctx, groupID)
	if err != nil {
		return err
	}
	memberSet := make(map[string]struct{}, len(knownMembers))
	for _, member := range knownMembers {
		memberSet[member.Nickname] = struct{}{}
	}

	for _, nickname := range desired {
		if _, ok := memberSet[nickname]; ok {
			continue
		}
		if err := owner.addMember(ctx, groupID, nickname); err != nil {
			return fmt.Errorf("добавление @%s: %w", nickname, err)
		}
	}
	return nil
}

func exerciseTemporaryMembership(ctx context.Context, users map[string]*apiClient, groupID string) error {
	owner := users[demoOwner.Nickname]
	invitee := users[demoTemporaryMember.Nickname]

	members, err := owner.listMembers(ctx, groupID)
	if err != nil {
		return fmt.Errorf("чтение состава группы перед приглашением: %w", err)
	}
	for _, member := range members {
		if member.Nickname == demoTemporaryMember.Nickname {
			if err := owner.removeMember(ctx, groupID, member.UserID); err != nil {
				return fmt.Errorf("удаление незавершённого приглашения: %w", err)
			}
		}
	}

	if err := owner.addMember(ctx, groupID, demoTemporaryMember.Nickname); err != nil {
		return fmt.Errorf("временное добавление @%s: %w", demoTemporaryMember.Nickname, err)
	}
	if err := invitee.sendMessage(ctx, groupID, "80000000-0000-4000-8000-000000000020", "Рад присоединиться к обсуждению"); err != nil {
		return fmt.Errorf("сообщение временного участника: %w", err)
	}

	members, err = owner.listMembers(ctx, groupID)
	if err != nil {
		return fmt.Errorf("чтение состава группы перед исключением: %w", err)
	}
	for _, member := range members {
		if member.Nickname == demoTemporaryMember.Nickname {
			if err := owner.removeMember(ctx, groupID, member.UserID); err != nil {
				return fmt.Errorf("исключение @%s: %w", demoTemporaryMember.Nickname, err)
			}
			return nil
		}
	}

	return fmt.Errorf("временный участник @%s не найден в составе группы", demoTemporaryMember.Nickname)
}

func seedMessages(ctx context.Context, users map[string]*apiClient, groups, directs map[string]string) error {
	for _, fixture := range demoMessages {
		chatID := groups[fixture.ChatKey]
		if fixture.ChatType == "direct" {
			chatID = directs[fixture.ChatKey]
		}
		if chatID == "" {
			return fmt.Errorf("для сообщения не найден чат %q", fixture.ChatKey)
		}
		if err := users[fixture.Sender].sendMessage(ctx, chatID, fixture.RequestID, fixture.Body); err != nil {
			return fmt.Errorf("сообщение @%s в %s: %w", fixture.Sender, fixture.ChatKey, err)
		}
	}
	return nil
}

func checkProfileVisibility(ctx context.Context, users map[string]*apiClient) error {
	if _, err := users[demoOwner.Nickname].findUser(ctx, demoSharedMember.Nickname); err != nil {
		return fmt.Errorf("общий участник должен видеть профиль @%s: %w", demoSharedMember.Nickname, err)
	}
	if _, err := users[demoOwner.Nickname].findUser(ctx, demoPublicMember.Nickname); err != nil {
		return fmt.Errorf("публичный профиль @%s должен находиться: %w", demoPublicMember.Nickname, err)
	}
	if err := expectNotFound(ctx, users[demoOwner.Nickname], demoPrivateMember.Nickname); err != nil {
		return fmt.Errorf("приватный профиль @%s: %w", demoPrivateMember.Nickname, err)
	}
	if err := expectNotFound(ctx, users[demoTemporaryMember.Nickname], demoSharedMember.Nickname); err != nil {
		return fmt.Errorf("профиль @%s должен быть скрыт без общей группы: %w", demoSharedMember.Nickname, err)
	}
	return nil
}

func expectNotFound(ctx context.Context, client *apiClient, nickname string) error {
	_, err := client.findUser(ctx, nickname)
	var apiErr *apiError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
		if err == nil {
			return fmt.Errorf("ожидался HTTP 404, профиль доступен")
		}
		return fmt.Errorf("ожидался HTTP 404, получено: %w", err)
	}
	return nil
}

func checkHistories(ctx context.Context, users map[string]*apiClient, groups, directs map[string]string) error {
	for _, fixture := range demoGroups {
		page, err := users[fixture.Owner].listMessages(ctx, groups[fixture.Key])
		if err != nil {
			return fmt.Errorf("история группы %q: %w", fixture.Title, err)
		}
		if len(page.Items) == 0 {
			return fmt.Errorf("история группы %q пуста после заполнения", fixture.Title)
		}
	}
	for _, fixture := range demoDirectChats {
		page, err := users[fixture.Owner].listMessages(ctx, directs[fixture.Key])
		if err != nil {
			return fmt.Errorf("история диалога %s: %w", fixture.Key, err)
		}
		if len(page.Items) == 0 {
			return fmt.Errorf("история диалога %s пуста после заполнения", fixture.Key)
		}
	}
	return nil
}

func exerciseSessionEndpoints(ctx context.Context, users map[string]*apiClient) error {
	for _, fixture := range demoUsers {
		client := users[fixture.Nickname]
		if err := client.logout(ctx); err != nil {
			return fmt.Errorf("выход @%s: %w", fixture.Nickname, err)
		}
		if err := client.login(ctx, fixture.Nickname, demoPassword); err != nil {
			return fmt.Errorf("повторный вход @%s: %w", fixture.Nickname, err)
		}
		if _, err := client.me(ctx); err != nil {
			return fmt.Errorf("проверка активной сессии @%s: %w", fixture.Nickname, err)
		}
	}
	return nil
}

func envOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
