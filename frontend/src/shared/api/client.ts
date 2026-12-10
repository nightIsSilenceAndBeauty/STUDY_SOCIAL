import type { ApiErrorPayload } from "./types";

const apiBaseUrl = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/$/, "");

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body !== undefined && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response;
  try {
    response = await fetch(`${apiBaseUrl}${path}`, {
      ...init,
      headers,
      credentials: "include",
    });
  } catch {
    throw new ApiError(
      0,
      "network_error",
      "Не удалось связаться с сервером. Проверьте подключение и повторите попытку.",
    );
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const payload = (await response.json().catch(() => null)) as ApiErrorPayload | null;
  if (!response.ok) {
    if (response.status === 401) {
      window.dispatchEvent(new Event("study-social:unauthorized"));
    }
    throw new ApiError(
      response.status,
      payload?.error?.code ?? "unknown_error",
      payload?.error?.message ?? "Запрос не выполнен. Попробуйте ещё раз.",
    );
  }

  return payload as T;
}

export function getApiErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) {
    return "Произошла непредвиденная ошибка. Попробуйте ещё раз.";
  }

  switch (error.code) {
    case "validation_error":
      if (error.message.includes("cannot create a direct chat with yourself")) {
        return "Нельзя открыть диалог с самим собой";
      }
      return error.message.replace(/^nickname:\s*/i, "");
    case "unauthorized":
      return "Сессия завершилась. Войдите в аккаунт ещё раз.";
    case "forbidden":
      return "У вас нет доступа к этому действию";
    case "not_found":
      return "Не удалось найти пользователя или чат.";
    case "conflict":
      return "Эти данные уже используются. Проверьте никнейм и попробуйте снова.";
    case "network_error":
      return error.message;
    default:
      return "Сервер временно не может выполнить запрос. Попробуйте позже.";
  }
}

export function apiUrl(path: string): string {
  return `${apiBaseUrl}${path}`;
}
