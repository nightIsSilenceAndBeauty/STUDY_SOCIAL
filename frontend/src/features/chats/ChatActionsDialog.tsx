import { useState, type FormEvent } from "react";
import { createGroup, findUserByNickname, openDirectChat } from "../../shared/api/chats";
import { ApiError, getApiErrorMessage } from "../../shared/api/client";
import type { Chat } from "../../shared/api/types";
import { normalizeNickname } from "../../shared/lib/validation";
import { Icon } from "../../shared/ui/Icon";

interface ChatActionsDialogProps {
  mode: "direct" | "group";
  currentUserNickname: string;
  onClose: () => void;
  onComplete: (chat: Chat) => void;
}

export function ChatActionsDialog({
  mode,
  currentUserNickname,
  onClose,
  onComplete,
}: ChatActionsDialogProps) {
  const [nickname, setNickname] = useState("");
  const [title, setTitle] = useState("");
  const [memberNickname, setMemberNickname] = useState("");
  const [members, setMembers] = useState<string[]>([]);
  const [memberFeedback, setMemberFeedback] = useState<{
    message: string;
    type: "success" | "error";
  } | null>(null);
  const [checkingMember, setCheckingMember] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const isDirect = mode === "direct";

  async function addGroupMember() {
    const candidate = normalizeNickname(memberNickname);
    setMemberFeedback(null);
    if (!/^[A-Za-z0-9_]{3,32}$/.test(candidate)) {
      setMemberFeedback({
        message: "Введите ник из 3–32 латинских букв, цифр или знака _",
        type: "error",
      });
      return;
    }
    if (candidate.toLowerCase() === currentUserNickname.toLowerCase()) {
      setMembers((current) =>
        current.filter((member) => member.toLowerCase() !== currentUserNickname.toLowerCase()),
      );
      setMemberFeedback({
        message: "Вы уже будете участником группы как её создатель",
        type: "success",
      });
      return;
    }
    if (members.some((member) => member.toLowerCase() === candidate.toLowerCase())) {
      setMemberFeedback({ message: `@${candidate} уже добавлен`, type: "success" });
      return;
    }

    setCheckingMember(true);
    try {
      const user = await findUserByNickname(candidate);
      setMembers((current) => [...current, user.nickname]);
      setMemberNickname("");
      setMemberFeedback({
        message: `Пользователь @${user.nickname} найден и добавлен`,
        type: "success",
      });
    } catch (requestError) {
      setMemberFeedback({
        message:
          requestError instanceof ApiError && requestError.code === "not_found"
            ? `Пользователь @${candidate} не найден или его профиль недоступен`
            : getApiErrorMessage(requestError),
        type: "error",
      });
    } finally {
      setCheckingMember(false);
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    const directNickname = normalizeNickname(nickname);
    if (isDirect && directNickname.toLowerCase() === currentUserNickname.toLowerCase()) {
      setError("Нельзя открыть диалог с самим собой");
      return;
    }
    setSubmitting(true);
    try {
      const chat = isDirect
        ? await openDirectChat(directNickname)
        : await createGroup({
            title: title.trim(),
            members: members.filter(
              (member) => member.toLowerCase() !== currentUserNickname.toLowerCase(),
            ),
          });
      onComplete(chat);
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

  return (
    <div
      className="modal-backdrop"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <section
        className="dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="chat-dialog-title"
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
          <Icon name={isDirect ? "message" : "group"} size={22} />
        </span>
        <span className="eyebrow">НОВОЕ ОБЩЕНИЕ</span>
        <h2 id="chat-dialog-title">{isDirect ? "Начать диалог" : "Создать группу"}</h2>
        <p>
          {isDirect
            ? "Введите точный ник участника — мы откроем ваш личный чат."
            : "Придумайте название и пригласите участников по никнейму."}
        </p>
        <form className="dialog__form" onSubmit={submit}>
          {isDirect ? (
            <label className="field-label" htmlFor="direct-nickname">
              Никнейм участника
            </label>
          ) : (
            <label className="field-label" htmlFor="group-title">
              Название группы
            </label>
          )}
          <div className="input-shell">
            {isDirect && <span className="input-prefix">@</span>}
            <input
              autoFocus
              id={isDirect ? "direct-nickname" : "group-title"}
              value={isDirect ? nickname : title}
              onChange={(event) =>
                isDirect
                  ? setNickname(event.target.value.replace(/^@/, ""))
                  : setTitle(event.target.value)
              }
              placeholder={isDirect ? "Например, alex_42" : "Например, команда проекта"}
              maxLength={isDirect ? 32 : 120}
              required
            />
          </div>
          {!isDirect && (
            <>
              <label className="field-label field-label--spaced" htmlFor="group-members">
                Участники <span className="field-optional">необязательно</span>
              </label>
              <div className="member-entry">
                <div className="input-shell">
                  <span className="input-prefix">@</span>
                  <input
                    id="group-members"
                    value={memberNickname}
                    onChange={(event) => {
                      setMemberNickname(event.target.value.replace(/^@/, ""));
                      setMemberFeedback(null);
                    }}
                    onKeyDown={(event) => {
                      if (event.key === "Enter") {
                        event.preventDefault();
                        void addGroupMember();
                      }
                    }}
                    placeholder="Никнейм участника"
                    maxLength={32}
                    autoComplete="off"
                  />
                </div>
                <button
                  className="button button--quiet member-add-button"
                  type="button"
                  onClick={() => void addGroupMember()}
                  disabled={checkingMember || !memberNickname.trim()}
                >
                  {checkingMember ? "Проверяем…" : "Добавить"}
                </button>
              </div>
              {memberFeedback && (
                <p
                  className={`field-help member-feedback member-feedback--${memberFeedback.type}`}
                  role="status"
                  aria-live="polite"
                >
                  {memberFeedback.message}
                </p>
              )}
              {members.length > 0 && (
                <div className="member-chips" aria-label="Добавленные участники">
                  {members.map((member) => (
                    <span className="member-chip" key={member}>
                      @{member}
                      <button
                        type="button"
                        aria-label={`Убрать @${member}`}
                        onClick={() => setMembers((current) => current.filter((item) => item !== member))}
                      >
                        ×
                      </button>
                    </span>
                  ))}
                </div>
              )}
            </>
          )}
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
            {submitting ? "Создаём…" : isDirect ? "Открыть диалог" : "Создать группу"}
          </button>
        </form>
      </section>
    </div>
  );
}
