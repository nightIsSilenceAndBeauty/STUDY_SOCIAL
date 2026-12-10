import type { RefObject } from "react";
import type { Message } from "../../../shared/api/types";
import { Avatar } from "../../../shared/ui/Avatar";
import { Icon } from "../../../shared/ui/Icon";

interface MessageListProps {
  messages: Message[];
  currentUserId: string;
  loading: boolean;
  loadingOlder: boolean;
  hasOlder: boolean;
  error: string;
  listRef: RefObject<HTMLDivElement | null>;
  onLoadOlder: () => void;
  onRetry: () => void;
}

export function MessageList({
  messages,
  currentUserId,
  loading,
  loadingOlder,
  hasOlder,
  error,
  listRef,
  onLoadOlder,
  onRetry,
}: MessageListProps) {
  return (
    <div className="message-list" ref={listRef} aria-live="polite" aria-label="Сообщения">
      {hasOlder && (
        <button className="load-older" type="button" onClick={onLoadOlder} disabled={loadingOlder}>
          {loadingOlder ? "Загружаем…" : "Загрузить предыдущие сообщения"}
        </button>
      )}
      {loading && messages.length === 0 && (
        <div className="message-state">
          <span className="loading-mark" />
          Загружаем переписку…
        </div>
      )}
      {error && (
        <div className="message-state message-state--error" role="alert">
          <p>{error}</p>
          <button className="text-button" type="button" onClick={onRetry}>
            Повторить
          </button>
        </div>
      )}
      {!loading && !error && messages.length === 0 && (
        <div className="message-empty">
          <span className="empty-illustration">
            <Icon name="spark" size={24} />
          </span>
          <strong>Начните разговор</strong>
          <p>Первое сообщение — хороший повод познакомиться</p>
        </div>
      )}
      {messages.map((message, index) => {
        const own = message.sender_id === currentUserId;
        const previous = messages[index - 1];
        const showAuthor = !own && previous?.sender_id !== message.sender_id;

        return (
          <article
            className={`message-row ${own ? "message-row--own" : ""}`}
            key={message.id}
          >
            {!own && (
              <span className="message-avatar-slot">
                {showAuthor && <Avatar name="У" size="small" color={message.sender_id.length} />}
              </span>
            )}
            <div className="message-content">
              {showAuthor && <span className="message-author">Участник</span>}
              <div className={`message-bubble ${own ? "message-bubble--own" : ""}`}>
                <p>{message.body}</p>
                <time dateTime={message.created_at}>
                  {new Intl.DateTimeFormat("ru", {
                    hour: "2-digit",
                    minute: "2-digit",
                  }).format(new Date(message.created_at))}
                </time>
              </div>
            </div>
          </article>
        );
      })}
    </div>
  );
}
