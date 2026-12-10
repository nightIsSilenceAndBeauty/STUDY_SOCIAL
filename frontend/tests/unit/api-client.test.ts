import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, apiUrl, getApiErrorMessage, request } from "../../src/shared/api/client";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("request", () => {
  it("sends cookies and JSON headers and returns the decoded response", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ id: "user-1" }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const result = await request<{ id: string }>("/api/v1/test", {
      method: "POST",
      body: JSON.stringify({ nickname: "student_1" }),
    });

    expect(result).toEqual({ id: "user-1" });
    expect(fetchMock).toHaveBeenCalledOnce();
    const [url, options] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("http://api.test/api/v1/test");
    expect(options).toMatchObject({
      credentials: "include",
      method: "POST",
    });
    expect(new Headers(options.headers).get("Content-Type")).toBe("application/json");
  });

  it("returns undefined for a successful 204 response", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    await expect(request<void>("/api/v1/test", { method: "DELETE" })).resolves.toBeUndefined();
  });

  it("dispatches the session-expired event and preserves structured API errors", async () => {
    const onUnauthorized = vi.fn();
    window.addEventListener("study-social:unauthorized", onUnauthorized);
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ error: { code: "unauthorized", message: "expired" } }), {
          status: 401,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await expect(request("/api/v1/me")).rejects.toMatchObject({
      status: 401,
      code: "unauthorized",
      message: "expired",
    });
    expect(onUnauthorized).toHaveBeenCalledOnce();
    window.removeEventListener("study-social:unauthorized", onUnauthorized);
  });

  it("uses a fallback when an error response is not JSON", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("not-json", { status: 500 })),
    );
    await expect(request("/api/v1/me")).rejects.toMatchObject({
      code: "unknown_error",
      message: "Запрос не выполнен. Попробуйте ещё раз.",
    });
  });

  it("converts fetch failures into a network ApiError", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
    await expect(request("/api/v1/me")).rejects.toMatchObject({
      status: 0,
      code: "network_error",
    });
  });
});

describe("getApiErrorMessage", () => {
  it.each([
    [new ApiError(400, "validation_error", "nickname: invalid format"), "invalid format"],
    [
      new ApiError(400, "validation_error", "cannot create a direct chat with yourself"),
      "Нельзя открыть диалог с самим собой",
    ],
    [
      new ApiError(401, "unauthorized", "ignored"),
      "Сессия завершилась. Войдите в аккаунт ещё раз.",
    ],
    [new ApiError(403, "forbidden", "ignored"), "У вас нет доступа к этому действию"],
    [new ApiError(404, "not_found", "ignored"), "Не удалось найти пользователя или чат."],
    [
      new ApiError(409, "conflict", "ignored"),
      "Эти данные уже используются. Проверьте никнейм и попробуйте снова.",
    ],
    [new ApiError(0, "network_error", "offline"), "offline"],
    [
      new ApiError(500, "internal_error", "secret server details"),
      "Сервер временно не может выполнить запрос. Попробуйте позже.",
    ],
    [new Error("unexpected"), "Произошла непредвиденная ошибка. Попробуйте ещё раз."],
  ])("maps %s into a safe user-facing message", (error, message) => {
    expect(getApiErrorMessage(error)).toBe(message);
  });
});

describe("apiUrl", () => {
  it("joins the configured API base URL with a path", () => {
    expect(apiUrl("/api/v1/events")).toBe("http://api.test/api/v1/events");
  });
});
