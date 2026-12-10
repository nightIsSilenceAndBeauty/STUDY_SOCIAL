import type { Chat } from "../../../shared/api/types";
import { Avatar } from "../../../shared/ui/Avatar";
import { Icon } from "../../../shared/ui/Icon";

interface ChatHeaderProps {
  chat: Chat;
  title: string;
  subtitle: string;
  peerNickname?: string;
  peerAvatarName: string;
  onBack: () => void;
  onOpenProfile: () => void;
  onOpenMembers: () => void;
}

export function ChatHeader({
  chat,
  title,
  subtitle,
  peerNickname,
  peerAvatarName,
  onBack,
  onOpenProfile,
  onOpenMembers,
}: ChatHeaderProps) {
  return (
    <header className="chat-header">
      <button
        className="icon-button chat-header__back"
        type="button"
        onClick={onBack}
        aria-label="Назад к чатам"
      >
        <Icon name="arrow-left" />
      </button>
      {chat.kind === "group" ? (
        <button
          className="chat-header__group-identity"
          type="button"
          aria-label={`Открыть участников группы ${title}`}
          onClick={onOpenMembers}
        >
          <Avatar name={title} color={0} />
          <span className="chat-header__group-copy">
            <span className="chat-header__group-title">{title}</span>
            <span className="chat-header__group-subtitle">{subtitle}</span>
          </span>
        </button>
      ) : peerNickname ? (
        <button
          className="chat-header__profile-identity"
          type="button"
          aria-label={`Открыть профиль @${peerNickname}`}
          onClick={onOpenProfile}
        >
          <Avatar name={peerAvatarName} color={3} />
          <span className="chat-header__group-copy">
            <span className="chat-header__group-title">{title}</span>
            <span className="chat-header__group-subtitle">{subtitle}</span>
          </span>
        </button>
      ) : (
        <>
          <Avatar name={title} color={3} />
          <div className="chat-header__identity">
            <h1>{title}</h1>
            <p>{subtitle}</p>
          </div>
        </>
      )}
    </header>
  );
}
