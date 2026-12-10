import { useEffect, useState } from "react";
import { Link, useLocation, useParams } from "react-router";
import { useAuth } from "../app/use-auth";
import { ApiError, getApiErrorMessage } from "../shared/api/client";
import { findUserByNickname, getPublicUserByNickname } from "../shared/api/chats";
import type { PublicProfile, User } from "../shared/api/types";
import { Avatar } from "../shared/ui/Avatar";
import { Icon } from "../shared/ui/Icon";

type ProfileState =
  | { nickname: string; status: "loading" }
  | { nickname: string; status: "available"; profile: User | PublicProfile }
  | { nickname: string; status: "unavailable" }
  | { nickname: string; status: "error"; message: string };

const nicknamePattern = /^[A-Za-z0-9_]{3,32}$/;

export function UserProfilePage() {
  const { nickname = "" } = useParams();
  const location = useLocation();
  const { user, ready } = useAuth();
  const [state, setState] = useState<ProfileState>({ nickname, status: "loading" });

  useEffect(() => {
    if (!ready || !nicknamePattern.test(nickname)) return;

    let active = true;

    const request = user ? findUserByNickname(nickname) : getPublicUserByNickname(nickname);

    request
      .then((profile) => {
        if (active) setState({ nickname, status: "available", profile });
      })
      .catch((error: unknown) => {
        if (!active) return;

        if (error instanceof ApiError && error.code === "not_found") {
          setState({ nickname, status: "unavailable" });
          return;
        }

        setState({ nickname, status: "error", message: getApiErrorMessage(error) });
      });

    return () => {
      active = false;
    };
  }, [nickname, ready, user]);

  const profile =
    state.nickname === nickname && state.status === "available" ? state.profile : null;
  const displayName = profile?.display_name?.trim();
  const profileNickname = profile?.nickname ?? nickname;
  const isValidNickname = nicknamePattern.test(nickname);
  const loading =
    !ready || (isValidNickname && (state.nickname !== nickname || state.status === "loading"));
  const error = state.nickname === nickname && state.status === "error" ? state.message : "";
  const unavailable =
    !isValidNickname || (state.nickname === nickname && state.status === "unavailable");
  const returnTo = (location.state as { from?: unknown } | null)?.from;
  const backTo =
    typeof returnTo === "string" && (returnTo === "/chats" || returnTo.startsWith("/chats/"))
      ? returnTo
      : user
        ? "/chats"
        : "/";

  return (
    <main className="public-user-page">
      <header className="public-user-topbar">
        <Link className="brand" to={backTo}>
          <span className="brand-mark">
            <Icon name="spark" size={17} />
          </span>
          <span>
            study<span className="brand-dot">.</span>social
          </span>
        </Link>
        <Link className="button button--quiet" to={backTo}>
          <Icon name="arrow-left" size={17} />
          {user ? "К чатам" : "На главную"}
        </Link>
      </header>

      <section className="public-user-card" aria-label={`Профиль @${nickname}`}>
        {loading ? (
          <div className="public-user-state" role="status">
            <span className="loading-mark" />
            Загружаем профиль…
          </div>
        ) : error ? (
          <div className="public-user-state public-user-state--error" role="alert">
            <Avatar name={nickname} size="large" color={3} />
            <h1>@{nickname}</h1>
            <p>{error}</p>
          </div>
        ) : unavailable ? (
          <div className="public-user-identity">
            <Avatar name={nickname} size="large" color={3} />
            <h1>@{nickname}</h1>
          </div>
        ) : (
          <div className="public-user-identity">
            <Avatar name={displayName || profileNickname} size="large" color={3} />
            <h1>{displayName || `@${profileNickname}`}</h1>
            {displayName && <span>@{profileNickname}</span>}
            {profile?.about?.trim() && <p>{profile.about.trim()}</p>}
          </div>
        )}
      </section>
    </main>
  );
}
