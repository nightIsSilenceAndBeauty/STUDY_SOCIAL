import { request } from "./client";
import type { Chat, ChatMember, Message, MessagePage, PublicProfile, User } from "./types";

export interface CreateGroupInput {
  title: string;
  members: string[];
}

export interface ProfilePatchInput {
  display_name?: string;
  about?: string;
  profile_visibility?: "public" | "shared_groups" | "private";
}

export function listChats(): Promise<Chat[]> {
  return request<Chat[]>("/api/v1/chats");
}

export function openDirectChat(nickname: string): Promise<Chat> {
  return request<Chat>("/api/v1/chats/direct", {
    method: "POST",
    body: JSON.stringify({ nickname }),
  });
}

export function createGroup(input: CreateGroupInput): Promise<Chat> {
  return request<Chat>("/api/v1/chats/groups", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function addMember(chatId: string, nickname: string): Promise<void> {
  return request<void>(`/api/v1/chats/${encodeURIComponent(chatId)}/members`, {
    method: "POST",
    body: JSON.stringify({ nickname }),
  });
}

export function listChatMembers(chatId: string): Promise<ChatMember[]> {
  return request<ChatMember[]>(`/api/v1/chats/${encodeURIComponent(chatId)}/members`);
}

export function findUserByNickname(nickname: string): Promise<User> {
  return request<User>(`/api/v1/users/by-nickname/${encodeURIComponent(nickname)}`);
}

export function getPublicUserByNickname(nickname: string): Promise<PublicProfile> {
  return request<PublicProfile>(`/api/v1/public/users/${encodeURIComponent(nickname)}`);
}

export function removeMember(chatId: string, userId: string): Promise<void> {
  return request<void>(
    `/api/v1/chats/${encodeURIComponent(chatId)}/members/${encodeURIComponent(userId)}`,
    { method: "DELETE" },
  );
}

export function listMessages(
  chatId: string,
  options: { limit?: number; before?: string } = {},
): Promise<MessagePage> {
  const query = new URLSearchParams();
  if (options.limit !== undefined) query.set("limit", String(options.limit));
  if (options.before) query.set("before", options.before);
  const suffix = query.size > 0 ? `?${query.toString()}` : "";
  return request<MessagePage>(`/api/v1/chats/${encodeURIComponent(chatId)}/messages${suffix}`);
}

export interface SendMessageInput {
  client_request_id: string;
  body: string;
}

export function sendMessage(chatId: string, input: SendMessageInput): Promise<Message> {
  return request<Message>(`/api/v1/chats/${encodeURIComponent(chatId)}/messages`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateProfile(input: ProfilePatchInput): Promise<User> {
  return request<User>("/api/v1/me/profile", {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}
