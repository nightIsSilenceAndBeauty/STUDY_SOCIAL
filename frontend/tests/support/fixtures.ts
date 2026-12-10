import type { Chat, Message, User } from "../../src/shared/api/types";

export const currentUser: User = {
  id: "user-1",
  nickname: "study_user",
  display_name: "Анна Иванова",
  about: "Люблю учиться вместе",
  profile_visibility: "shared_groups",
};

export const studyGroup: Chat = {
  id: "chat-1",
  kind: "group",
  title: "Команда проекта",
  owner_id: currentUser.id,
  created_at: "2026-12-10T10:00:00.000Z",
};

export const firstMessage: Message = {
  id: "message-1",
  chat_id: studyGroup.id,
  sender_id: "user-2",
  body: "Начинаем обсуждение проекта",
  created_at: "2026-12-10T10:05:00.000Z",
};
