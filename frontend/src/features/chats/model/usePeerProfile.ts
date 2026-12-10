import { useEffect, useState } from "react";
import { ApiError, getApiErrorMessage } from "../../../shared/api/client";
import { findUserByNickname } from "../../../shared/api/chats";
import type { User } from "../../../shared/api/types";

interface PeerProfileState {
  requestKey: string;
  profile: User | null;
  loading: boolean;
  error: string;
}

export function usePeerProfile(nickname?: string, chatId?: string) {
  const requestKey = nickname ? `${chatId ?? ""}:${nickname}` : "";
  const [state, setState] = useState<PeerProfileState>({
    requestKey: "",
    profile: null,
    loading: false,
    error: "",
  });

  useEffect(() => {
    if (!nickname) return;

    let active = true;
    const currentRequestKey = `${chatId ?? ""}:${nickname}`;

    findUserByNickname(nickname)
      .then((profile) => {
        if (active)
          setState({ requestKey: currentRequestKey, profile, loading: false, error: "" });
      })
      .catch((requestError: unknown) => {
        if (!active) return;
        setState({
          requestKey: currentRequestKey,
          profile: null,
          loading: false,
          error:
            requestError instanceof ApiError && requestError.code === "not_found"
              ? "Профиль скрыт настройками видимости"
              : getApiErrorMessage(requestError),
        });
      });

    return () => {
      active = false;
    };
  }, [chatId, nickname]);

  const stateMatchesRequest = state.requestKey === requestKey;

  return {
    profile: stateMatchesRequest ? state.profile : null,
    loading: Boolean(nickname) && (!stateMatchesRequest || state.loading),
    error: stateMatchesRequest ? state.error : "",
  };
}
