import { act, renderHook, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";
import type { User } from "../../src/shared/api/types";
import { usePeerProfile } from "../../src/features/chats/model/usePeerProfile";
import { server } from "../support/server";

const api = "http://api.test/api/v1";

const visibleProfile: User = {
  id: "peer-1",
  nickname: "peer_1",
  display_name: "Участник группы",
  about: "Изучаю биологию",
  profile_visibility: "shared_groups",
};

describe("usePeerProfile", () => {
  it("loads a profile and exposes loading state while the request is pending", async () => {
    let finishRequest: (() => void) | undefined;
    server.use(
      http.get(`${api}/users/by-nickname/peer_1`, async () => {
        await new Promise<void>((resolve) => {
          finishRequest = resolve;
        });
        return HttpResponse.json(visibleProfile);
      }),
    );

    const { result } = renderHook(() => usePeerProfile("peer_1", "chat-1"));
    expect(result.current).toEqual({ profile: null, loading: true, error: "" });

    await waitFor(() => expect(finishRequest).toBeDefined());
    await act(async () => finishRequest?.());
    await waitFor(() => expect(result.current.profile).toEqual(visibleProfile));
    expect(result.current.loading).toBe(false);
    expect(result.current.error).toBe("");
  });

  it("uses the same privacy-safe message for missing and hidden profiles", async () => {
    server.use(
      http.get(`${api}/users/by-nickname/hidden_user`, () =>
        HttpResponse.json(
          { error: { code: "not_found", message: "not found" } },
          { status: 404 },
        ),
      ),
    );

    const { result } = renderHook(() => usePeerProfile("hidden_user", "chat-1"));

    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.profile).toBeNull();
    expect(result.current.error).toBe("Профиль скрыт настройками видимости");
  });

  it("does not show a previous profile while switching chats and ignores stale responses", async () => {
    let finishOldRequest: (() => void) | undefined;
    const nextProfile = { ...visibleProfile, id: "peer-2", nickname: "peer_2" };
    server.use(
      http.get(`${api}/users/by-nickname/peer_1`, async () => {
        await new Promise<void>((resolve) => {
          finishOldRequest = resolve;
        });
        return HttpResponse.json(visibleProfile);
      }),
      http.get(`${api}/users/by-nickname/peer_2`, () => HttpResponse.json(nextProfile)),
    );

    const { result, rerender } = renderHook(
      ({ nickname, chatId }: { nickname?: string; chatId?: string }) =>
        usePeerProfile(nickname, chatId),
      { initialProps: { nickname: "peer_1", chatId: "chat-1" } },
    );
    await waitFor(() => expect(finishOldRequest).toBeDefined());

    rerender({ nickname: "peer_2", chatId: "chat-2" });
    await waitFor(() => expect(result.current.profile).toEqual(nextProfile));
    expect(result.current.loading).toBe(false);

    await act(async () => finishOldRequest?.());
    expect(result.current.profile).toEqual(nextProfile);
  });
});
