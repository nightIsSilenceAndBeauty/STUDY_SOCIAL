export interface User {
  id: string;
  nickname: string;
  display_name?: string;
  about?: string;
  profile_visibility?: ProfileVisibility;
}

export interface PublicProfile {
  nickname: string;
  display_name?: string;
  about?: string;
}

export type ProfileVisibility = "public" | "shared_groups" | "private";

export interface Chat {
  id: string;
  kind: "direct" | "group";
  title: string;
  owner_id?: string;
  peer_nickname?: string;
  peer_display_name?: string;
  created_at: string;
}

export interface ChatMember {
  user_id: string;
  nickname: string;
  display_name?: string;
  role: "owner" | "member";
  joined_at: string;
}

export interface Message {
  id: string;
  chat_id: string;
  sender_id: string;
  body: string;
  created_at: string;
}

export interface MessagePage {
  items: Message[];
  next_cursor?: string;
}

export interface ApiErrorPayload {
  error?: {
    code?: string;
    message?: string;
  };
}

export interface MessageCreatedEvent {
  type: "message.created";
  chat_id: string;
  message: Message;
}

export interface ChatMembershipEvent {
  type: "chat.member_added" | "chat.member_removed";
  chat_id: string;
}
