import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { App } from "../../src/app/App";
import { AuthProvider } from "../../src/app/auth-context";
import { MemberManagerDialog } from "../../src/features/chats/MemberManagerDialog";
import { ChatHeader } from "../../src/features/chats/ui/ChatHeader";
import type { Chat, User } from "../../src/shared/api/types";
import { server } from "../support/server";

const api = "http://api.test/api/v1";

function renderPage(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <AuthProvider>
        <App />
      </AuthProvider>
    </MemoryRouter>,
  );
}

describe("public user profile page", () => {
  it("loads a public profile for an unauthenticated visitor", async () => {
    const publicProfile: User = {
      id: "user-public",
      nickname: "maria_42",
      display_name: "Мария Соколова",
      about: "Интересуюсь backend-разработкой",
    };
    server.use(
      http.get(`${api}/me`, () =>
        HttpResponse.json(
          { error: { code: "unauthorized", message: "not signed in" } },
          { status: 401 },
        ),
      ),
      http.get(`${api}/public/users/maria_42`, () => HttpResponse.json(publicProfile)),
    );

    renderPage("/user/maria_42");

    expect(await screen.findByRole("heading", { name: "Мария Соколова" })).toBeInTheDocument();
    expect(screen.getByText("@maria_42")).toBeInTheDocument();
    expect(screen.getByText("Интересуюсь backend-разработкой")).toBeInTheDocument();
  });

  it("shows a minimal identity without description when the profile is unavailable", async () => {
    server.use(
      http.get(`${api}/me`, () =>
        HttpResponse.json(
          { error: { code: "unauthorized", message: "not signed in" } },
          { status: 401 },
        ),
      ),
      http.get(`${api}/public/users/hidden_user`, () =>
        HttpResponse.json(
          { error: { code: "not_found", message: "not found" } },
          { status: 404 },
        ),
      ),
    );

    renderPage("/user/hidden_user");

    expect(await screen.findByRole("heading", { name: "@hidden_user" })).toBeInTheDocument();
    expect(screen.queryByText("Профиль недоступен")).not.toBeInTheDocument();
    expect(screen.queryByText(/about|описание/i)).not.toBeInTheDocument();
  });

  it("uses the signed-in visibility-aware lookup for profiles in shared groups", async () => {
    const currentUser: User = {
      id: "viewer-1",
      nickname: "viewer_1",
      display_name: "Текущий пользователь",
      profile_visibility: "private",
    };
    const sharedProfile: User = {
      id: "peer-1",
      nickname: "peer_1",
      display_name: "Участник группы",
      about: "Изучаю биологию",
      profile_visibility: "shared_groups",
    };
    server.use(
      http.get(`${api}/me`, () => HttpResponse.json(currentUser)),
      http.get(`${api}/users/by-nickname/peer_1`, () => HttpResponse.json(sharedProfile)),
    );

    renderPage("/user/peer_1");

    expect(await screen.findByRole("heading", { name: "Участник группы" })).toBeInTheDocument();
    expect(screen.getByText("Изучаю биологию")).toBeInTheDocument();
  });

  it("opens the existing profile preview from the direct-chat identity", async () => {
    const user = userEvent.setup();
    const onOpenProfile = vi.fn();
    const chat: Chat = {
      id: "chat-1",
      kind: "direct",
      title: "",
      peer_nickname: "peer_1",
      created_at: "2026-12-10T10:00:00.000Z",
    };

    render(
      <MemoryRouter>
        <ChatHeader
          chat={chat}
          title="Участник группы"
          subtitle="@peer_1"
          peerNickname="peer_1"
          peerAvatarName="Участник группы"
          onBack={() => undefined}
          onOpenProfile={onOpenProfile}
          onOpenMembers={() => undefined}
        />
      </MemoryRouter>,
    );

    await user.click(screen.getByRole("button", { name: "Открыть профиль @peer_1" }));
    expect(onOpenProfile).toHaveBeenCalledOnce();
  });

  it("opens the profile preview from a group member and links its identity to the page", async () => {
    const user = userEvent.setup();
    const group: Chat = {
      id: "group-1",
      kind: "group",
      title: "Учебная группа",
      created_at: "2026-12-10T10:00:00.000Z",
    };
    server.use(
      http.get(`${api}/chats/group-1/members`, () =>
        HttpResponse.json([
          {
            user_id: "peer-1",
            nickname: "peer_1",
            display_name: "Участник группы",
            role: "member",
            joined_at: "2026-12-10T10:00:00.000Z",
          },
        ]),
      ),
      http.get(`${api}/users/by-nickname/peer_1`, () =>
        HttpResponse.json({
          id: "peer-1",
          nickname: "peer_1",
          display_name: "Участник группы",
          about: "Изучаю биологию",
          profile_visibility: "shared_groups",
        }),
      ),
    );

    render(
      <MemoryRouter>
        <MemberManagerDialog
          chat={group}
          canManage={false}
          onClose={() => undefined}
          onChanged={() => undefined}
        />
      </MemoryRouter>,
    );

    await user.click(await screen.findByRole("button", { name: "Открыть профиль @peer_1" }));

    expect(
      await screen.findByRole("link", { name: "Открыть страницу профиля @peer_1" }),
    ).toHaveAttribute("href", "/user/peer_1");
    expect(screen.getByText("Изучаю биологию")).toBeInTheDocument();
  });
});
