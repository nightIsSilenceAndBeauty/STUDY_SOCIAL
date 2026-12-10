package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"study-social/backend/internal/domain"
	"study-social/backend/internal/repository/postgres"
)

func TestPostgresMigrationsAndRegistration(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()

	if err := repositories.Migrate(ctx); err != nil {
		t.Fatalf("second Migrate() call should be safe: %v", err)
	}

	user := createTestUser(t, repositories, "alice")
	userID, err := repositories.SessionUser(ctx, "session-alice")
	if err != nil {
		t.Fatalf("SessionUser() error = %v", err)
	}
	if userID != user.ID {
		t.Fatalf("SessionUser() = %q, want %q", userID, user.ID)
	}

	if _, err := repositories.CreateUserAndSession(
		ctx,
		"ALICE",
		"alice",
		"Alice",
		"integration-test-password-hash",
		"session-duplicate-alice",
		time.Now().Add(time.Hour),
	); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate case-insensitive nickname error = %v, want ErrConflict", err)
	}
}

func TestPostgresDirectChatAndMessageIdempotency(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()
	owner := createTestUser(t, repositories, "direct_owner")
	member := createTestUser(t, repositories, "direct_member")
	setTestUserVisibility(t, repositories, member.ID, "public")

	direct, err := repositories.Direct(ctx, owner.ID, member.Nickname)
	if err != nil {
		t.Fatalf("Direct() error = %v", err)
	}
	directAgain, err := repositories.Direct(ctx, owner.ID, member.Nickname)
	if err != nil {
		t.Fatalf("second Direct() error = %v", err)
	}
	if direct.ID != directAgain.ID {
		t.Fatalf("direct chat IDs differ: %q and %q", direct.ID, directAgain.ID)
	}
	assertActiveMember(t, repositories, direct.ID, owner.ID, true)
	assertActiveMember(t, repositories, direct.ID, member.ID, true)

	requestID := "ce3f0d7b-bf66-45a3-bacd-d728812f245e"
	message, err := repositories.SendMessage(ctx, owner.ID, direct.ID, requestID, "first message")
	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	retry, err := repositories.SendMessage(ctx, owner.ID, direct.ID, requestID, "retry body")
	if err != nil {
		t.Fatalf("idempotent SendMessage() error = %v", err)
	}
	if retry.ID != message.ID || retry.Body != "first message" {
		t.Fatalf("retry returned message %+v, want original message %+v", retry, message)
	}

	page, err := repositories.Messages(ctx, member.ID, direct.ID, "", 50)
	if err != nil {
		t.Fatalf("Messages() error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != message.ID {
		t.Fatalf("history = %+v, want one copy of message %q", page.Items, message.ID)
	}

	otherChat, err := repositories.CreateGroup(ctx, owner.ID, "Another chat", nil)
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}
	if _, err = repositories.SendMessage(ctx, owner.ID, otherChat.ID, requestID, "different chat"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("reusing request ID in another chat error = %v, want ErrConflict", err)
	}
}

func TestPostgresGroupMembershipCanBeRevokedAndRestored(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()
	owner := createTestUser(t, repositories, "group_owner")
	member := createTestUser(t, repositories, "group_member")
	setTestUserVisibility(t, repositories, member.ID, "public")
	group, err := repositories.CreateGroup(ctx, owner.ID, "Integration group", nil)
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}

	if err = repositories.AddMember(ctx, member.ID, group.ID, owner.Nickname); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner AddMember() error = %v, want ErrForbidden", err)
	}
	if err = repositories.AddMember(ctx, owner.ID, group.ID, member.Nickname); err != nil {
		t.Fatalf("AddMember() error = %v", err)
	}
	assertActiveMember(t, repositories, group.ID, member.ID, true)

	if err = repositories.RemoveMember(ctx, owner.ID, group.ID, owner.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("owner removing themselves error = %v, want ErrForbidden", err)
	}
	if err = repositories.RemoveMember(ctx, owner.ID, group.ID, member.ID); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	assertActiveMember(t, repositories, group.ID, member.ID, false)
	if _, err = repositories.Messages(ctx, member.ID, group.ID, "", 50); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("removed member history error = %v, want ErrForbidden", err)
	}
	if err = repositories.AddMember(ctx, owner.ID, group.ID, member.Nickname); err != nil {
		t.Fatalf("re-add member error = %v", err)
	}
	assertActiveMember(t, repositories, group.ID, member.ID, true)
}

func TestPostgresGroupMemberListIncludesOnlyActiveMembers(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()
	owner := createTestUser(t, repositories, "roster_owner")
	member := createTestUser(t, repositories, "roster_member")
	outsider := createTestUser(t, repositories, "roster_outsider")
	setTestUserVisibility(t, repositories, member.ID, "public")
	group, err := repositories.CreateGroup(ctx, owner.ID, "Roster group", []string{member.Nickname})
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}

	members, err := repositories.ListMembers(ctx, owner.ID, group.ID)
	if err != nil {
		t.Fatalf("ListMembers() error = %v", err)
	}
	if len(members) != 2 || members[0].UserID != owner.ID || members[0].Role != "owner" ||
		members[1].UserID != member.ID || members[1].Nickname != member.Nickname || members[1].Role != "member" ||
		members[0].JoinedAt.IsZero() || members[1].JoinedAt.IsZero() {
		t.Fatalf("ListMembers() = %+v, want owner then active member", members)
	}

	if _, err = repositories.ListMembers(ctx, outsider.ID, group.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("ListMembers() for non-member error = %v, want ErrForbidden", err)
	}

	if err = repositories.RemoveMember(ctx, owner.ID, group.ID, member.ID); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	members, err = repositories.ListMembers(ctx, owner.ID, group.ID)
	if err != nil {
		t.Fatalf("ListMembers() after removal error = %v", err)
	}
	if len(members) != 1 || members[0].UserID != owner.ID {
		t.Fatalf("ListMembers() after removal = %+v, want only owner", members)
	}
}

func TestPostgresProfileVisibilityUsesActiveSharedGroups(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()
	owner := createTestUser(t, repositories, "profile_owner")
	viewer := createTestUser(t, repositories, "profile_viewer")
	setTestUserVisibility(t, repositories, viewer.ID, "public")

	visibility := "shared_groups"
	if _, err := repositories.UpdateProfile(ctx, owner.ID, nil, nil, &visibility); err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}
	if _, err := repositories.VisibleUser(ctx, viewer.ID, owner.Nickname); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("profile without shared group error = %v, want ErrNotFound", err)
	}

	if _, err := repositories.Direct(ctx, owner.ID, viewer.Nickname); err != nil {
		t.Fatalf("Direct() error = %v", err)
	}
	if _, err := repositories.VisibleUser(ctx, viewer.ID, owner.Nickname); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("profile with only direct chat error = %v, want ErrNotFound", err)
	}

	group, err := repositories.CreateGroup(ctx, owner.ID, "Shared group", []string{viewer.Nickname})
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}
	if _, err = repositories.VisibleUser(ctx, viewer.ID, owner.Nickname); err != nil {
		t.Fatalf("profile with shared active group error = %v", err)
	}

	if err = repositories.RemoveMember(ctx, owner.ID, group.ID, viewer.ID); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	if _, err = repositories.VisibleUser(ctx, viewer.ID, owner.Nickname); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("profile after leaving shared group error = %v, want ErrNotFound", err)
	}

	visibility = "public"
	if _, err = repositories.UpdateProfile(ctx, owner.ID, nil, nil, &visibility); err != nil {
		t.Fatalf("make profile public: %v", err)
	}
	if _, err = repositories.VisibleUser(ctx, viewer.ID, owner.Nickname); err != nil {
		t.Fatalf("public profile lookup error = %v", err)
	}
}

func TestPostgresPublicProfileLookupOnlyReturnsPublicProfiles(t *testing.T) {
	repositories := newTestRepositories(t)
	ctx := context.Background()
	publicUser := createTestUser(t, repositories, "public_profile")
	privateUser := createTestUser(t, repositories, "private_profile")
	sharedUser := createTestUser(t, repositories, "shared_profile")

	publicVisibility := "public"
	if _, err := repositories.UpdateProfile(ctx, publicUser.ID, nil, nil, &publicVisibility); err != nil {
		t.Fatalf("make public profile visible: %v", err)
	}
	sharedVisibility := "shared_groups"
	if _, err := repositories.UpdateProfile(ctx, sharedUser.ID, nil, nil, &sharedVisibility); err != nil {
		t.Fatalf("make shared profile visible: %v", err)
	}

	got, err := repositories.PublicUser(ctx, " PUBLIC_PROFILE ")
	if err != nil {
		t.Fatalf("PublicUser() for public profile error = %v", err)
	}
	if got.ID != publicUser.ID || got.Nickname != publicUser.Nickname || got.Visibility != "public" {
		t.Fatalf("PublicUser() = %+v, want public user %q", got, publicUser.ID)
	}

	for _, nickname := range []string{privateUser.Nickname, sharedUser.Nickname, "missing_profile"} {
		if _, err := repositories.PublicUser(ctx, nickname); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("PublicUser(%q) error = %v, want ErrNotFound", nickname, err)
		}
	}
}

func newTestRepositories(t *testing.T) *postgres.Repositories {
	t.Helper()

	databaseURL := os.Getenv("STUDY_SOCIAL_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set STUDY_SOCIAL_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	adminPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}

	schema := fmt.Sprintf("integration_%d", time.Now().UnixNano())
	schemaName := pgx.Identifier{schema}.Sanitize()
	if _, err = adminPool.Exec(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		adminPool.Close()
		t.Fatalf("create isolated integration schema: %v", err)
	}

	var testPool *pgxpool.Pool
	t.Cleanup(func() {
		if testPool != nil {
			testPool.Close()
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, cleanupErr := adminPool.Exec(cleanupCtx, "DROP SCHEMA "+schemaName+" CASCADE"); cleanupErr != nil {
			t.Errorf("drop integration schema: %v", cleanupErr)
		}
		adminPool.Close()
	})

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse integration database URL: %v", err)
	}
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = make(map[string]string)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema + ",public"

	testPool, err = pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("connect with isolated search_path: %v", err)
	}

	repositories := &postgres.Repositories{DB: testPool}

	if err = repositories.Migrate(ctx); err != nil {
		t.Fatalf("migrate isolated schema: %v", err)
	}
	return repositories
}

func createTestUser(t *testing.T, repositories *postgres.Repositories, nickname string) domain.User {
	t.Helper()

	user, err := repositories.CreateUserAndSession(
		context.Background(),
		nickname,
		strings.ToLower(nickname),
		"Test User",
		"integration-test-password-hash",
		"session-"+nickname,
		time.Now().Add(time.Hour),
	)
	if err != nil {
		t.Fatalf("create integration user %q: %v", nickname, err)
	}
	return user
}

func setTestUserVisibility(t *testing.T, repositories *postgres.Repositories, userID, visibility string) {
	t.Helper()
	if _, err := repositories.UpdateProfile(context.Background(), userID, nil, nil, &visibility); err != nil {
		t.Fatalf("set integration user %q profile visibility to %q: %v", userID, visibility, err)
	}
}

func assertActiveMember(t *testing.T, repositories *postgres.Repositories, chatID, userID string, want bool) {
	t.Helper()

	active, err := repositories.IsActiveMember(context.Background(), userID, chatID)
	if err != nil {
		t.Fatalf("IsActiveMember() error = %v", err)
	}
	if active != want {
		t.Fatalf("IsActiveMember() = %t, want %t", active, want)
	}
}
