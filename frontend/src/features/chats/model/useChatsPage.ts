import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useAuth } from "../../../app/use-auth";
import { getApiErrorMessage } from "../../../shared/api/client";
import { listChats, listMessages, sendMessage } from "../../../shared/api/chats";
import { connectToEvents, type RealtimeEvent } from "../../../shared/api/events";
import type { Chat, Message } from "../../../shared/api/types";

const PAGE_SIZE = 50;

interface ChatMessageState {
  chatId: string;
  messages: Message[];
  nextCursor?: string;
  error: string;
  status: "ready" | "loading" | "error";
}

function uniqueSortedMessages(messages: Message[]): Message[] {
  const byId = new Map(messages.map((message) => [message.id, message]));
  return [...byId.values()].sort((left, right) =>
    left.created_at.localeCompare(right.created_at),
  );
}

export function useChatsPage() {
  const { user, signOut } = useAuth();
  const { chatId } = useParams();
  const navigate = useNavigate();
  const [chats, setChats] = useState<Chat[]>([]);
  const [loadingChats, setLoadingChats] = useState(true);
  const [chatListError, setChatListError] = useState("");
  const [messageState, setMessageState] = useState<ChatMessageState | null>(null);
  const [loadingOlder, setLoadingOlder] = useState(false);
  const [sending, setSending] = useState(false);
  const [realtimeConnected, setRealtimeConnected] = useState(false);
  const [notice, setNotice] = useState("");
  const realtimeHandler = useRef<(event: RealtimeEvent) => void>(() => undefined);
  const pendingMessage = useRef<{
    chatId: string;
    body: string;
    clientRequestId: string;
  } | null>(null);

  const activeChat = useMemo(() => chats.find((chat) => chat.id === chatId), [chats, chatId]);
  const activeChatId = activeChat?.id;
  const currentMessageState = messageState?.chatId === chatId ? messageState : null;
  const messages = currentMessageState?.messages ?? [];
  const nextCursor = currentMessageState?.nextCursor;
  const loadingMessages = Boolean(
    chatId && (!currentMessageState || currentMessageState.status === "loading"),
  );
  const messageError = currentMessageState?.error ?? "";

  const refreshChats = useCallback(async () => {
    try {
      setChats(await listChats());
      setChatListError("");
    } catch (error) {
      setChatListError(getApiErrorMessage(error));
    } finally {
      setLoadingChats(false);
    }
  }, []);

  useEffect(() => {
    void refreshChats();
  }, [refreshChats]);

  const refreshMessages = useCallback(async (id: string) => {
    setMessageState((current) => ({
      chatId: id,
      messages: current?.chatId === id ? current.messages : [],
      status: "loading",
      error: "",
    }));
    try {
      const page = await listMessages(id, { limit: PAGE_SIZE });
      setMessageState((current) => ({
        chatId: id,
        messages: uniqueSortedMessages([
          ...page.items.reverse(),
          ...(current?.chatId === id ? current.messages : []),
        ]),
        nextCursor: page.next_cursor,
        status: "ready",
        error: "",
      }));
    } catch (error) {
      setMessageState((current) => ({
        chatId: id,
        messages: current?.chatId === id ? current.messages : [],
        status: "error",
        error: getApiErrorMessage(error),
      }));
    }
  }, []);

  useEffect(() => {
    if (!chatId || loadingChats) return;
    if (activeChatId !== chatId) {
      navigate("/chats", { replace: true });
      return;
    }

    let active = true;
    listMessages(chatId, { limit: PAGE_SIZE })
      .then((page) => {
        if (!active) return;
        setMessageState((current) => ({
          chatId,
          messages: uniqueSortedMessages([
            ...page.items.reverse(),
            ...(current?.chatId === chatId ? current.messages : []),
          ]),
          nextCursor: page.next_cursor,
          status: "ready",
          error: "",
        }));
      })
      .catch((error: unknown) => {
        if (!active) return;
        setMessageState((current) => ({
          chatId,
          messages: current?.chatId === chatId ? current.messages : [],
          status: "error",
          error: getApiErrorMessage(error),
        }));
      });

    return () => {
      active = false;
    };
  }, [activeChatId, chatId, loadingChats, navigate]);

  const handleRealtimeEvent = useCallback(
    (event: RealtimeEvent) => {
      if (event.type === "message.created") {
        if (event.chat_id === chatId) {
          setMessageState((current) =>
            current?.chatId === event.chat_id
              ? {
                  ...current,
                  messages: uniqueSortedMessages([...current.messages, event.message]),
                }
              : {
                  chatId: event.chat_id,
                  messages: [event.message],
                  status: "ready",
                  error: "",
                },
          );
        }
        return;
      }

      void refreshChats();
      if (event.type === "chat.member_removed" && event.chat_id === chatId) {
        setNotice("Ваш доступ к группе завершён.");
        navigate("/chats", { replace: true });
      }
    },
    [chatId, navigate, refreshChats],
  );

  useEffect(() => {
    realtimeHandler.current = handleRealtimeEvent;
  }, [handleRealtimeEvent]);

  useEffect(
    () => connectToEvents((event) => realtimeHandler.current(event), setRealtimeConnected),
    [],
  );

  useEffect(() => {
    if (!notice) return;
    const timeout = window.setTimeout(() => setNotice(""), 5000);
    return () => window.clearTimeout(timeout);
  }, [notice]);

  const selectChat = (chat: Chat) => navigate(`/chats/${chat.id}`);

  function handleChatOpened(chat: Chat) {
    setChats((current) =>
      current.some((existing) => existing.id === chat.id) ? current : [chat, ...current],
    );
    navigate(`/chats/${chat.id}`);
  }

  async function loadOlderMessages() {
    if (!chatId || !nextCursor || loadingOlder) return;
    setLoadingOlder(true);
    try {
      const page = await listMessages(chatId, { limit: PAGE_SIZE, before: nextCursor });
      setMessageState((current) =>
        current?.chatId === chatId
          ? {
              ...current,
              messages: uniqueSortedMessages([...page.items.reverse(), ...current.messages]),
              nextCursor: page.next_cursor,
              error: "",
            }
          : current,
      );
    } catch (error) {
      setMessageState((current) =>
        current?.chatId === chatId ? { ...current, error: getApiErrorMessage(error) } : current,
      );
    } finally {
      setLoadingOlder(false);
    }
  }

  async function submitMessage(body: string) {
    if (!chatId) return;

    const pending = pendingMessage.current;
    const clientRequestId =
      pending?.chatId === chatId && pending.body === body
        ? pending.clientRequestId
        : crypto.randomUUID();
    pendingMessage.current = { chatId, body, clientRequestId };

    setSending(true);
    try {
      const saved = await sendMessage(chatId, { client_request_id: clientRequestId, body });
      if (pendingMessage.current?.clientRequestId === clientRequestId) {
        pendingMessage.current = null;
      }

      setMessageState((current) =>
        current?.chatId === chatId
          ? { ...current, messages: uniqueSortedMessages([...current.messages, saved]) }
          : current,
      );
    } finally {
      setSending(false);
    }
  }

  async function handleLogout() {
    await signOut();
    navigate("/", { replace: true });
  }

  return {
    user,
    chatId,
    chats,
    loadingChats,
    chatListError,
    activeChat,
    messages,
    loadingMessages,
    loadingOlder,
    sending,
    hasOlder: Boolean(nextCursor),
    messageError,
    realtimeConnected,
    notice,
    setNotice,
    refreshChats,
    refreshMessages,
    selectChat,
    handleChatOpened,
    loadOlderMessages,
    submitMessage,
    handleLogout,
    navigate,
  };
}
