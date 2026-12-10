import { useEffect, useRef, useState } from "react";
import type { Chat, Message, User } from "../../shared/api/types";
import { DirectProfileDialog } from "./DirectProfileDialog";
import { MemberManagerDialog } from "./MemberManagerDialog";
import { usePeerProfile } from "./model/usePeerProfile";
import { ChatHeader } from "./ui/ChatHeader";
import { MessageComposer } from "./ui/MessageComposer";
import { MessageList } from "./ui/MessageList";

interface ChatWindowProps {
  chat: Chat;
  user: User;
  messages: Message[];
  loading: boolean;
  loadingOlder: boolean;
  sending: boolean;
  hasOlder: boolean;
  error: string;
  onSend: (body: string) => Promise<void>;
  onLoadOlder: () => Promise<void>;
  onRetry: () => void;
  onMembershipChanged: () => void;
  onBack: () => void;
}

export function ChatWindow({
  chat,
  user,
  messages,
  loading,
  loadingOlder,
  sending,
  hasOlder,
  error,
  onSend,
  onLoadOlder,
  onRetry,
  onMembershipChanged,
  onBack,
}: ChatWindowProps) {
  const [manageMembers, setManageMembers] = useState(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const listRef = useRef<HTMLDivElement>(null);
  const initialScrollDone = useRef(false);
  const previousMessageCount = useRef(0);
  const peerNickname = chat.kind === "direct" ? chat.peer_nickname : undefined;
  const {
    profile,
    loading: profileLoading,
    error: profileError,
  } = usePeerProfile(peerNickname, chat.id);
  const peerDisplayName = profile?.display_name?.trim();
  const title =
    chat.kind === "group" ? chat.title || "Учебная группа" : peerDisplayName || "Личный диалог";
  const subtitle =
    chat.kind === "group"
      ? "Учебная группа"
      : peerNickname
        ? `@${peerNickname}`
        : "Личный диалог";
  const canManage = chat.kind === "group" && chat.owner_id === user.id;

  useEffect(() => {
    const list = listRef.current;
    if (!list || loading) return;

    const nearBottom = list.scrollHeight - list.scrollTop - list.clientHeight < 120;
    if (
      !initialScrollDone.current ||
      (messages.length > previousMessageCount.current && nearBottom)
    ) {
      list.scrollTop = list.scrollHeight;
    }
    initialScrollDone.current = true;
    previousMessageCount.current = messages.length;
  }, [loading, messages]);

  async function loadOlder() {
    const list = listRef.current;
    const previousHeight = list?.scrollHeight ?? 0;
    const previousTop = list?.scrollTop ?? 0;
    await onLoadOlder();
    requestAnimationFrame(() => {
      if (list) list.scrollTop = previousTop + list.scrollHeight - previousHeight;
    });
  }

  return (
    <section className="chat-window" aria-label={`Чат: ${title}`}>
      <ChatHeader
        chat={chat}
        title={title}
        subtitle={subtitle}
        peerNickname={peerNickname}
        peerAvatarName={peerDisplayName || peerNickname || title}
        onBack={onBack}
        onOpenProfile={() => setProfileOpen(true)}
        onOpenMembers={() => setManageMembers(true)}
      />

      <div className="conversation-context">
        <span className="context-line" />
        <span>
          {chat.kind === "group"
            ? "Место, где идеи становятся общими"
            : "Личный разговор — только между вами"}
        </span>
        <span className="context-line" />
      </div>

      <MessageList
        messages={messages}
        currentUserId={user.id}
        loading={loading}
        loadingOlder={loadingOlder}
        hasOlder={hasOlder}
        error={error}
        listRef={listRef}
        onLoadOlder={() => void loadOlder()}
        onRetry={onRetry}
      />
      <MessageComposer sending={sending} onSend={onSend} />

      {manageMembers && (
        <MemberManagerDialog
          chat={chat}
          canManage={canManage}
          onClose={() => setManageMembers(false)}
          onChanged={onMembershipChanged}
        />
      )}
      {profileOpen && peerNickname && (
        <DirectProfileDialog
          nickname={peerNickname}
          profile={profile}
          loading={profileLoading}
          error={profileError}
          onClose={() => setProfileOpen(false)}
        />
      )}
    </section>
  );
}
