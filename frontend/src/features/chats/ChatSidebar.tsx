import { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router";
import { getApiErrorMessage } from "../../shared/api/client";
import type { Chat, User } from "../../shared/api/types";
import { Avatar } from "../../shared/ui/Avatar";
import { Icon } from "../../shared/ui/Icon";
import { ChatActionsDialog } from "./ChatActionsDialog";

interface ChatSidebarProps {
  chats: Chat[];
  user: User;
  selectedChatId?: string;
  loading: boolean;
  error: string;
  realtimeConnected: boolean;
  onSelect: (chat: Chat) => void;
  onChatOpened: (chat: Chat) => void;
  onRetry: () => void;
  onLogout: () => Promise<void>;
}

export function ChatSidebar({
  chats,
  user,
  selectedChatId,
  loading,
  error,
  realtimeConnected,
  onSelect,
  onChatOpened,
  onRetry,
  onLogout,
}: ChatSidebarProps) {
  const [filter, setFilter] = useState("");
  const [dialog, setDialog] = useState<"direct" | "group" | null>(null);
  const [menuOpen, setMenuOpen] = useState(false);
  const [logoutError, setLogoutError] = useState("");
  const [loggingOut, setLoggingOut] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const visibleChats = useMemo(() => {
    const query = filter.trim().toLocaleLowerCase();
    return chats.filter(
      (chat) =>
        !query ||
        chat.title.toLocaleLowerCase().includes(query) ||
        chat.peer_display_name?.toLocaleLowerCase().includes(query) ||
        chat.peer_nickname?.toLocaleLowerCase().includes(query),
    );
  }, [chats, filter]);

  async function handleLogout() {
    setLogoutError("");
    setLoggingOut(true);
    try {
      await onLogout();
    } catch (logoutFailure) {
      setLogoutError(getApiErrorMessage(logoutFailure));
    } finally {
      setLoggingOut(false);
    }
  }

  useEffect(() => {
    if (!menuOpen) return;

    function handlePointerDown(event: PointerEvent) {
      if (event.target instanceof Node && !menuRef.current?.contains(event.target)) {
        setMenuOpen(false);
      }
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setMenuOpen(false);
    }

    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [menuOpen]);

  return (
    <>
      <aside className="chat-sidebar">
        <header className="sidebar-header">
          <Link className="brand" to="/chats">
            <span className="brand-mark">
              <Icon name="spark" size={17} />
            </span>
            <span>
              study<span className="brand-dot">.</span>social
            </span>
          </Link>
          <div className="sidebar-menu-wrap" ref={menuRef}>
            <button
              className="icon-button sidebar-menu"
              type="button"
              aria-label="Открыть меню"
              aria-expanded={menuOpen}
              aria-controls="sidebar-account-menu"
              onClick={() => setMenuOpen((open) => !open)}
            >
              <Icon name="more" />
            </button>
            {menuOpen && (
              <div className="sidebar-account-menu" id="sidebar-account-menu">
                <Link to="/profile" onClick={() => setMenuOpen(false)}>
                  Мой профиль
                </Link>
                <button type="button" onClick={() => void handleLogout()} disabled={loggingOut}>
                  {loggingOut ? "Выходим…" : "Выйти из аккаунта"}
                </button>
              </div>
            )}
          </div>
        </header>

        <div className="sidebar-greeting">
          <div>
            <span className="eyebrow">ВАШЕ ПРОСТРАНСТВО</span>
            <h1>
              Общение
              <br />
              по делу<span>.</span>
            </h1>
          </div>
          <div className="greeting-orbit">
            <Icon name="spark" size={24} />
          </div>
        </div>

        <div className="sidebar-section-heading">
          <div>
            <h2>
              Ваши чаты <span className="count-pill">{chats.length}</span>
            </h2>
          </div>
          <button
            className="icon-button icon-button--soft"
            type="button"
            aria-label="Создать группу"
            onClick={() => setDialog("group")}
          >
            <Icon name="plus" />
          </button>
        </div>

        <div className="chat-search">
          <Icon name="search" size={17} />
          <input
            aria-label="Поиск по чатам"
            value={filter}
            onChange={(event) => setFilter(event.target.value)}
            placeholder="Найти чат"
          />
          {filter && (
            <button
              className="search-clear"
              type="button"
              onClick={() => setFilter("")}
              aria-label="Очистить поиск"
            >
              <Icon name="close" size={15} />
            </button>
          )}
        </div>

        <button className="find-people" type="button" onClick={() => setDialog("direct")}>
          <span className="find-people__icon">
            <Icon name="search" size={17} />
          </span>
          <span>
            <strong>Найти человека</strong>
            <small>Открыть личный диалог</small>
          </span>
          <Icon name="arrow-left" className="find-people__arrow" size={16} />
        </button>

        <div className="chat-list" aria-label="Список чатов">
          {loading && (
            <div className="chat-list-state">
              <span className="loading-mark loading-mark--small" />
              Загружаем чаты…
            </div>
          )}
          {!loading && error && (
            <div className="chat-list-state chat-list-state--error">
              <p>{error}</p>
              <button className="text-button" type="button" onClick={onRetry}>
                Попробовать снова
              </button>
            </div>
          )}
          {!loading && !error && visibleChats.length === 0 && (
            <div className="chat-list-empty">
              <span className="empty-illustration">
                <Icon name="message" size={22} />
              </span>
              <strong>{filter ? "Ничего не найдено" : "Пока тихо"}</strong>
              <p>
                {filter ? "Попробуйте изменить запрос." : "Создайте первый диалог или группу."}
              </p>
            </div>
          )}
          {!loading &&
            !error &&
            visibleChats.map((chat, index) => (
              <button
                className={`chat-list-item ${chat.id === selectedChatId ? "is-selected" : ""}`}
                key={chat.id}
                type="button"
                onClick={() => onSelect(chat)}
                aria-current={chat.id === selectedChatId ? "page" : undefined}
              >
                <Avatar
                  name={
                    chat.kind === "group"
                      ? chat.title || "Группа"
                      : chat.peer_display_name || "Личный диалог"
                  }
                  color={index}
                />
                <span className="chat-list-item__text">
                  <strong>
                    {chat.kind === "group"
                      ? chat.title || "Новая группа"
                      : chat.peer_display_name || "Личный диалог"}
                  </strong>
                  <small>
                    {chat.kind === "group"
                      ? "Учебная группа"
                      : chat.peer_nickname
                        ? `@${chat.peer_nickname}`
                        : "Личный диалог"}
                  </small>
                </span>
                <span className="chat-list-item__date">
                  {new Intl.DateTimeFormat("ru", { day: "numeric", month: "short" }).format(
                    new Date(chat.created_at),
                  )}
                </span>
              </button>
            ))}
        </div>

        <footer className="sidebar-footer">
          <div className={`connection-state ${realtimeConnected ? "is-online" : ""}`}>
            <span className="connection-dot" />
            {realtimeConnected ? "Вы на связи" : "Подключаемся…"}
          </div>
          {logoutError && (
            <p className="sidebar-alert" role="alert">
              {logoutError}
            </p>
          )}
          <div className="user-card">
            <Link className="user-card__profile" to="/profile">
              <Avatar name={user.display_name || user.nickname} size="small" />
              <span>
                <strong>{user.display_name || user.nickname}</strong>
                <small>@{user.nickname}</small>
              </span>
            </Link>
            <button
              className="icon-button user-card__logout"
              type="button"
              onClick={handleLogout}
              disabled={loggingOut}
              aria-label="Выйти"
            >
              <Icon name="logout" size={18} />
            </button>
          </div>
        </footer>
      </aside>
      {dialog && (
        <ChatActionsDialog
          mode={dialog}
          currentUserNickname={user.nickname}
          onClose={() => setDialog(null)}
          onComplete={(chat) => {
            setDialog(null);
            onChatOpened(chat);
          }}
        />
      )}
    </>
  );
}
