import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { MemoryRouter } from "react-router";
import { describe, expect, it } from "vitest";
import { App } from "../../src/app/App";
import { AuthProvider } from "../../src/app/auth-context";
import type { Message } from "../../src/shared/api/types";
import { server } from "../support/server";
import { currentUser, firstMessage, studyGroup } from "../support/fixtures";
import { installEventSourceMock, TestEventSource } from "../support/event-source";

const api = "http://api.test/api/v1";

function renderApp(initialPath = "/") {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <AuthProvider>
        <App />
      </AuthProvider>
    </MemoryRouter>,
  );
}

describe("application flow", () => {
  it("registers, opens a chat, sends a message, and renders an SSE message", async () => {
    const user = userEvent.setup();
    let registrationBody: Record<string, unknown> | undefined;
    let sentMessage: Message | undefined;

    installEventSourceMock();
    server.use(
      http.get(`${api}/me`, () =>
        HttpResponse.json(
          { error: { code: "unauthorized", message: "not signed in" } },
          { status: 401 },
        ),
      ),
      http.post(`${api}/auth/register`, async ({ request }) => {
        registrationBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json(currentUser, { status: 201 });
      }),
      http.get(`${api}/chats`, () => HttpResponse.json([studyGroup])),
      http.get(`${api}/chats/${studyGroup.id}/messages`, () =>
        HttpResponse.json({ items: [firstMessage] }),
      ),
      http.post(`${api}/chats/${studyGroup.id}/messages`, async ({ request }) => {
        const body = (await request.json()) as { body: string; client_request_id: string };
        sentMessage = {
          id: "message-sent",
          chat_id: studyGroup.id,
          sender_id: currentUser.id,
          body: body.body,
          created_at: "2026-12-10T10:06:00.000Z",
        };
        return HttpResponse.json(sentMessage, { status: 201 });
      }),
    );

    const { unmount } = renderApp();
    await user.click(await screen.findByRole("button", { name: "Создать аккаунт" }));
    await user.type(screen.getByRole("textbox", { name: "Имя" }), "  Анна Иванова  ");
    await user.type(screen.getByRole("textbox", { name: "Никнейм" }), "study_user");
    await user.type(screen.getByLabelText("Пароль"), "Valid123!");
    await user.click(screen.getByRole("button", { name: "Создать аккаунт" }));

    expect(await screen.findByRole("button", { name: /Команда проекта/ })).toBeInTheDocument();
    expect(registrationBody).toEqual({
      nickname: "study_user",
      display_name: "Анна Иванова",
      password: "Valid123!",
    });

    await user.click(screen.getByRole("button", { name: /Команда проекта/ }));
    expect(await screen.findByText(firstMessage.body)).toBeInTheDocument();
    const composer = screen.getByRole("textbox", { name: "Текст сообщения" });
    await user.type(composer, "  Мой ответ  ");
    await user.click(screen.getByRole("button", { name: "Отправить сообщение" }));

    expect(await screen.findByText("Мой ответ")).toBeInTheDocument();
    expect(sentMessage).toMatchObject({ body: "Мой ответ", sender_id: currentUser.id });

    const eventSource = TestEventSource.instances[0];
    expect(eventSource).toBeDefined();
    expect(eventSource?.url).toBe(`${api}/events`);
    expect(eventSource?.withCredentials).toBe(true);
    act(() => {
      eventSource?.emit("message.created", {
        type: "message.created",
        chat_id: studyGroup.id,
        message: {
          id: "message-sse",
          chat_id: studyGroup.id,
          sender_id: "user-2",
          body: "Получено в реальном времени",
          created_at: "2026-12-10T10:07:00.000Z",
        },
      });
    });
    expect(await screen.findByText("Получено в реальном времени")).toBeInTheDocument();
    unmount();
    expect(eventSource?.closed).toBe(true);
  });

  it("redirects an unauthenticated visitor away from a protected profile route", async () => {
    server.use(
      http.get(`${api}/me`, () =>
        HttpResponse.json(
          { error: { code: "unauthorized", message: "expired" } },
          { status: 401 },
        ),
      ),
    );

    renderApp("/profile");

    expect(await screen.findByRole("heading", { name: "С возвращением" })).toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { name: "Настройки профиля" }),
    ).not.toBeInTheDocument();
  });

  it("loads profile data and persists a visibility change through the API", async () => {
    const user = userEvent.setup();
    let profilePatch: Record<string, unknown> | undefined;
    server.use(
      http.get(`${api}/me`, () => HttpResponse.json(currentUser)),
      http.patch(`${api}/me/profile`, async ({ request }) => {
        profilePatch = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({ ...currentUser, profile_visibility: "private" });
      }),
    );

    renderApp("/profile");
    const visibility = await screen.findByRole("radio", { name: /Только мне/ });
    await user.click(visibility);
    await user.click(screen.getByRole("button", { name: "Сохранить изменения" }));

    expect(await screen.findByRole("status")).toHaveTextContent("Изменения сохранены");
    await waitFor(() => {
      expect(profilePatch).toEqual({
        display_name: currentUser.display_name,
        about: currentUser.about,
        profile_visibility: "private",
      });
    });
  });
});
