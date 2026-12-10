import { apiUrl } from "./client";
import type { ChatMembershipEvent, MessageCreatedEvent } from "./types";

export type RealtimeEvent = MessageCreatedEvent | ChatMembershipEvent;

export function connectToEvents(
  onEvent: (event: RealtimeEvent) => void,
  onConnectionChange: (connected: boolean) => void,
): () => void {
  const source = new EventSource(apiUrl("/api/v1/events"), { withCredentials: true });

  source.onopen = () => onConnectionChange(true);
  source.onerror = () => onConnectionChange(false);

  const handleEvent = (event: MessageEvent<string>) => {
    try {
      onEvent(JSON.parse(event.data) as RealtimeEvent);
    } catch {
      // Ignore malformed event data; the next HTTP refresh restores the view.
    }
  };

  source.addEventListener("message.created", handleEvent as EventListener);
  source.addEventListener("chat.member_added", handleEvent as EventListener);
  source.addEventListener("chat.member_removed", handleEvent as EventListener);

  return () => source.close();
}
