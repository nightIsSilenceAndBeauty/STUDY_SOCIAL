import { useEffect, useState, type FormEvent } from "react";
import {
  addMember,
  findUserByNickname,
  listChatMembers,
  removeMember,
} from "../../shared/api/chats";
import { ApiError, getApiErrorMessage } from "../../shared/api/client";
import type { Chat, ChatMember, User } from "../../shared/api/types";
import { Avatar } from "../../shared/ui/Avatar";
import { Icon } from "../../shared/ui/Icon";
import { DirectProfileDialog } from "./DirectProfileDialog";

interface MemberManagerDialogProps {
  chat: Chat;
  canManage: boolean;
  onClose: () => void;
  onChanged: () => void;
}

export function MemberManagerDialog({
  chat,
  canManage,
  onClose,
  onChanged,
}: MemberManagerDialogProps) {
  const [mode, setMode] = useState<"add" | "remove" | "view">(canManage ? "add" : "view");
  const [nickname, setNickname] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [members, setMembers] = useState<ChatMember[]>([]);
  const [loadingMembers, setLoadingMembers] = useState(true);
  const [profileMember, setProfileMember] = useState<ChatMember | null>(null);
  const [profile, setProfile] = useState<User | null>(null);
  const [profileLoading, setProfileLoading] = useState(false);
  const [profileError, setProfileError] = useState("");

  useEffect(() => {
    let active = true;
    listChatMembers(chat.id)
      .then((result) => {
        if (active) setMembers(result);
      })
      .catch((requestError: unknown) => {
        if (active) setError(getApiErrorMessage(requestError));
      })
      .finally(() => {
        if (active) setLoadingMembers(false);
      });
    return () => {
      active = false;
    };
  }, [chat.id]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      if (mode === "add") {
        await addMember(chat.id, nickname.trim());
      }
      onChanged();
      onClose();
    } catch (requestError) {
      setError(
        requestError instanceof ApiError && requestError.code === "not_found"
          ? "Пользователь не найден или его профиль недоступен"
          : getApiErrorMessage(requestError),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleRemove(member: ChatMember) {
    setError("");
    setSubmitting(true);
    try {
      await removeMember(chat.id, member.user_id);
      setMembers((current) => current.filter((item) => item.user_id !== member.user_id));
      onChanged();
    } catch (requestError) {
      setError(getApiErrorMessage(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  async function openMemberProfile(member: ChatMember) {
    setProfileMember(member);
    setProfile(null);
    setProfileError("");
    setProfileLoading(true);
    try {
      setProfile(await findUserByNickname(member.nickname));
    } catch (requestError) {
      setProfileError(
        requestError instanceof ApiError && requestError.code === "not_found"
          ? "Профиль скрыт настройками видимости"
          : getApiErrorMessage(requestError),
      );
    } finally {
      setProfileLoading(false);
    }
  }

  return (
    <div
      className="modal-backdrop"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <section
        className="dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="member-dialog-title"
      >
        <button
          className="icon-button dialog__close"
          type="button"
          onClick={onClose}
          aria-label="Закрыть"
        >
          <Icon name="close" />
        </button>
        <span className="dialog__icon">
          <Icon name="group" size={22} />
        </span>
        <span className="eyebrow">УЧАСТНИКИ ГРУППЫ</span>
        <h2 id="member-dialog-title">
          {mode === "add"
            ? "Позвать участника"
            : mode === "remove"
              ? "Исключить участника"
              : "Участники группы"}
        </h2>
        <p>
          {mode === "add"
            ? "Добавьте человека по точному никнейму"
            : mode === "remove"
              ? "Выберите участника, которого нужно исключить из группы"
              : "Список участников этой группы"}
        </p>
        {canManage && (
          <div className="dialog-tabs" role="tablist" aria-label="Действие с участником">
            <button
              className={mode === "add" ? "dialog-tab is-active" : "dialog-tab"}
              type="button"
              role="tab"
              aria-selected={mode === "add"}
              onClick={() => {
                setMode("add");
                setError("");
              }}
            >
              Добавить
            </button>
            <button
              className={mode === "remove" ? "dialog-tab is-active" : "dialog-tab"}
              type="button"
              role="tab"
              aria-selected={mode === "remove"}
              onClick={() => {
                setMode("remove");
                setError("");
              }}
            >
              Исключить
            </button>
          </div>
        )}
        {mode === "add" ? (
          <form className="dialog__form" onSubmit={submit}>
            <label className="field-label" htmlFor="member-nickname">
              Никнейм участника
            </label>
            <div className="input-shell">
              <span className="input-prefix">@</span>
              <input
                autoFocus
                id="member-nickname"
                value={nickname}
                onChange={(event) => setNickname(event.target.value)}
                placeholder="Например, alex_42"
                maxLength={32}
                required
              />
            </div>
            {error && (
              <p className="form-alert" role="alert">
                {error}
              </p>
            )}
            <button
              className="button button--primary button--wide dialog__submit"
              type="submit"
              disabled={submitting}
            >
              {submitting ? "Подождите…" : "Добавить в группу"}
            </button>
          </form>
        ) : (
          <div className="dialog__form member-list" aria-label="Участники группы">
            {error && (
              <p className="form-alert" role="alert">
                {error}
              </p>
            )}
            {loadingMembers ? (
              <p className="member-list__state">Загружаем участников…</p>
            ) : (
              members.map((member) => (
                <div className="member-list__item" key={member.user_id}>
                  <button
                    className="member-list__profile-button"
                    type="button"
                    onClick={() => void openMemberProfile(member)}
                    aria-label={`Открыть профиль @${member.nickname}`}
                  >
                    <Avatar name={member.display_name || member.nickname} size="small" />
                    <span className="member-list__profile-copy">
                      <strong>{member.display_name || `@${member.nickname}`}</strong>
                      {member.display_name && <small>@{member.nickname}</small>}
                      <small>{member.role === "owner" ? "Владелец группы" : "Участник"}</small>
                    </span>
                  </button>
                  {member.role === "owner" ? (
                    <span className="member-list__owner">Владелец</span>
                  ) : mode === "remove" && canManage ? (
                    <button
                      className="text-button member-list__remove"
                      type="button"
                      disabled={submitting}
                      onClick={() => void handleRemove(member)}
                      aria-label={`Исключить @${member.nickname}`}
                    >
                      {submitting ? "…" : "Исключить"}
                    </button>
                  ) : null}
                </div>
              ))
            )}
          </div>
        )}
      </section>
      {profileMember && (
        <DirectProfileDialog
          nickname={profileMember.nickname}
          profile={profile}
          loading={profileLoading}
          error={profileError}
          onClose={() => setProfileMember(null)}
        />
      )}
    </div>
  );
}
