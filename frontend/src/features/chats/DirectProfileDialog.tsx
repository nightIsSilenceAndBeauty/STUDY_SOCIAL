import { Link, useLocation } from "react-router";
import type { User } from "../../shared/api/types";
import { Avatar } from "../../shared/ui/Avatar";
import { Icon } from "../../shared/ui/Icon";

interface DirectProfileDialogProps {
  nickname: string;
  profile: User | null;
  loading: boolean;
  error: string;
  onClose: () => void;
}

export function DirectProfileDialog({
  nickname,
  profile,
  loading,
  error,
  onClose,
}: DirectProfileDialogProps) {
  const location = useLocation();
  const displayName = profile?.display_name?.trim();
  const profileLink = `/user/${encodeURIComponent(nickname)}`;

  return (
    <div
      className="modal-backdrop"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <section
        className="dialog direct-profile-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="direct-profile-title"
      >
        <button
          className="icon-button dialog__close"
          type="button"
          onClick={onClose}
          aria-label="Закрыть профиль"
        >
          <Icon name="close" />
        </button>
        {loading ? (
          <div className="direct-profile-dialog__state" role="status">
            <span className="loading-mark" />
            Загружаем профиль…
          </div>
        ) : profile ? (
          <div className="direct-profile-card">
            <Link
              className="direct-profile-card__identity"
              to={profileLink}
              state={{ from: location.pathname }}
              aria-label={`Открыть страницу профиля @${nickname}`}
            >
              <Avatar name={displayName || nickname} size="large" color={3} />
              <h2 id="direct-profile-title">{displayName || `@${nickname}`}</h2>
              {displayName && (
                <span className="direct-profile-card__nickname">@{nickname}</span>
              )}
            </Link>
            {profile.about?.trim() && <p>{profile.about.trim()}</p>}
          </div>
        ) : (
          <div className="direct-profile-dialog__state">
            <Link
              className="direct-profile-card__identity"
              to={profileLink}
              state={{ from: location.pathname }}
              aria-label={`Открыть страницу профиля @${nickname}`}
            >
              <Avatar name={nickname} size="large" color={3} />
              <h2 id="direct-profile-title">@{nickname}</h2>
            </Link>
            <p>{error || "Профиль недоступен"}</p>
          </div>
        )}
      </section>
    </div>
  );
}
