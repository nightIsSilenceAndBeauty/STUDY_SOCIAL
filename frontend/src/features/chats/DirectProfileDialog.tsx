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
  const displayName = profile?.display_name?.trim();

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
          <div className="direct-profile-dialog__state">
            <span className="loading-mark" />
            Загружаем профиль…
          </div>
        ) : profile ? (
          <div className="direct-profile-card">
            <Avatar name={displayName || nickname} size="large" color={3} />
            <h2 id="direct-profile-title">{displayName || `@${nickname}`}</h2>
            {displayName && <span className="direct-profile-card__nickname">@{nickname}</span>}
            <p>{profile.about?.trim() || "Пользователь пока ничего не рассказал о себе"}</p>
          </div>
        ) : (
          <div className="direct-profile-dialog__state">
            <Avatar name={nickname} size="large" color={3} />
            <h2 id="direct-profile-title">@{nickname}</h2>
            <p>{error || "Профиль недоступен"}</p>
          </div>
        )}
      </section>
    </div>
  );
}
