package httptransport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"study-social/backend/internal/realtime"
)

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, 500, "internal_error", "streaming unsupported")
		return
	}
	client := &realtime.Client{UserID: id, Events: make(chan []byte, 32)}
	s.hub.Add(client)
	defer s.hub.Remove(client)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher.Flush()
	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case event, open := <-client.Events:
			if !open {
				return
			}
			var envelope struct {
				Type    string `json:"type"`
				ChatID  string `json:"chat_id"`
				Message struct {
					ChatID string `json:"chat_id"`
				} `json:"message"`
			}
			if json.Unmarshal(event, &envelope) != nil {
				continue
			}
			cookie, cookieErr := r.Cookie(s.cfg.CookieName)
			if cookieErr != nil {
				return
			}
			if _, authErr := s.auth.Authenticate(r.Context(), cookie.Value); authErr != nil {
				return
			}
			chatID := envelope.ChatID
			if chatID == "" {
				chatID = envelope.Message.ChatID
			}
			if envelope.Type != "chat.member_removed" {
				active, checkErr := s.chats.IsActiveMember(r.Context(), id, chatID)
				if checkErr != nil || !active {
					continue
				}
			}
			if chatID == "" {
				continue
			}
			eventName := envelope.Type
			if eventName == "" {
				eventName = "message.created"
			}
			if _, e := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, event); e != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			cookie, cookieErr := r.Cookie(s.cfg.CookieName)
			if cookieErr != nil {
				return
			}
			if _, authErr := s.auth.Authenticate(r.Context(), cookie.Value); authErr != nil {
				return
			}
			if _, e := fmt.Fprint(w, ": keepalive\n\n"); e != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) publishChatEvent(ctx context.Context, chat, eventType, extraUser string) {
	recipients, err := s.chats.Recipients(ctx, chat)
	if err != nil {
		return
	}

	payload := mustJSON(map[string]string{
		"type":    eventType,
		"chat_id": chat,
	})
	seen := make(map[string]bool, len(recipients)+1)
	for _, userID := range append(recipients, extraUser) {
		if userID == "" || seen[userID] {
			continue
		}
		s.hub.Publish(userID, payload)
		seen[userID] = true
	}
}

func mustJSON(value any) []byte {
	encoded, _ := json.Marshal(value)
	return encoded
}
