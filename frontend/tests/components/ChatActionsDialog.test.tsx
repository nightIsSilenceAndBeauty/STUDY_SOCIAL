import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";
import { ChatActionsDialog } from "../../src/features/chats/ChatActionsDialog";
import type { Chat, User } from "../../src/shared/api/types";
import { server } from "../support/server";

const api = "http://api.test/api/v1";
const peer: User = {
  id: "peer-1",
  nickname: "peer_1",
  display_name: "Участник группы",
};
const createdGroup: Chat = {
  id: "group-1",
  kind: "group",
  title: "Команда проекта",
  owner_id: "owner-1",
  created_at: "2026-12-10T10:00:00.000Z",
};
const directChat: Chat = {
  id: "direct-1",
  kind: "direct",
  title: "peer_1",
  peer_nickname: "peer_1",
  peer_display_name: "Участник группы",
  created_at: "2026-12-10T10:00:00.000Z",
};

describe("ChatActionsDialog", () => {
  it("looks up a member, prevents duplicates, and creates a group with the selected members", async () => {
    const user = userEvent.setup();
    const onComplete = vi.fn();
    const onClose = vi.fn();
    let lookupCount = 0;
    let groupRequest: { title: string; members: string[] } | undefined;

    server.use(
      http.get(`${api}/users/by-nickname/peer_1`, () => {
        lookupCount += 1;
        return HttpResponse.json(peer);
      }),
      http.post(`${api}/chats/groups`, async ({ request }) => {
        groupRequest = (await request.json()) as { title: string; members: string[] };
        return HttpResponse.json(createdGroup, { status: 201 });
      }),
    );
    render(
      <ChatActionsDialog
        mode="group"
        currentUserNickname="owner_1"
        onClose={onClose}
        onComplete={onComplete}
      />,
    );

    await user.type(screen.getByLabelText("Название группы"), "  Команда проекта  ");
    const nicknameInput = screen.getByPlaceholderText("Никнейм участника");
    await user.type(nicknameInput, "peer_1");
    await user.click(screen.getByRole("button", { name: "Добавить" }));
    expect(await screen.findByRole("status")).toHaveTextContent(
      "Пользователь @peer_1 найден и добавлен",
    );

    await user.type(nicknameInput, "PEER_1");
    await user.click(screen.getByRole("button", { name: "Добавить" }));
    expect(await screen.findByRole("status")).toHaveTextContent("@PEER_1 уже добавлен");
    expect(lookupCount).toBe(1);
    expect(screen.getByLabelText("Добавленные участники")).toHaveTextContent("@peer_1");

    await user.click(screen.getByRole("button", { name: "Создать группу" }));

    await waitFor(() => expect(onComplete).toHaveBeenCalledWith(createdGroup));
    expect(groupRequest).toEqual({ title: "Команда проекта", members: ["peer_1"] });
    expect(onClose).not.toHaveBeenCalled();
  });

  it("does not reveal whether a private or missing profile exists", async () => {
    const user = userEvent.setup();
    server.use(
      http.get(`${api}/users/by-nickname/hidden_user`, () =>
        HttpResponse.json(
          { error: { code: "not_found", message: "not found" } },
          { status: 404 },
        ),
      ),
    );
    render(
      <ChatActionsDialog
        mode="group"
        currentUserNickname="owner_1"
        onClose={vi.fn()}
        onComplete={vi.fn()}
      />,
    );

    await user.type(screen.getByPlaceholderText("Никнейм участника"), "hidden_user");
    await user.click(screen.getByRole("button", { name: "Добавить" }));

    expect(await screen.findByRole("status")).toHaveTextContent(
      "Пользователь @hidden_user не найден или его профиль недоступен",
    );
    expect(screen.queryByLabelText("Добавленные участники")).not.toBeInTheDocument();
  });

  it("rejects opening a direct chat with the current user before calling the API", async () => {
    const user = userEvent.setup();
    const onComplete = vi.fn();
    render(
      <ChatActionsDialog
        mode="direct"
        currentUserNickname="owner_1"
        onClose={vi.fn()}
        onComplete={onComplete}
      />,
    );

    await user.type(screen.getByLabelText("Никнейм участника"), "@OWNER_1");
    await user.click(screen.getByRole("button", { name: "Открыть диалог" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Нельзя открыть диалог с самим собой",
    );
    expect(onComplete).not.toHaveBeenCalled();
  });

  it("opens a direct chat with a normalized nickname", async () => {
    const user = userEvent.setup();
    const onComplete = vi.fn();
    let requestedNickname = "";
    server.use(
      http.post(`${api}/chats/direct`, async ({ request }) => {
        const body = (await request.json()) as { nickname: string };
        requestedNickname = body.nickname;
        return HttpResponse.json(directChat, { status: 201 });
      }),
    );
    render(
      <ChatActionsDialog
        mode="direct"
        currentUserNickname="owner_1"
        onClose={vi.fn()}
        onComplete={onComplete}
      />,
    );

    await user.type(screen.getByLabelText("Никнейм участника"), "peer_1");
    await user.click(screen.getByRole("button", { name: "Открыть диалог" }));

    await waitFor(() => expect(onComplete).toHaveBeenCalledWith(directChat));
    expect(requestedNickname).toBe("peer_1");
  });
});
