package httptransport

import (
	"errors"
	"net/http"
	"strconv"

	"study-social/backend/internal/dto"
)

func (s *Server) messages(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	chatID, ok := pathUUID(w, r, "chatId")
	if !ok {
		return
	}

	limit := 50
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			writeValidationError(w, errors.New("limit: допустимое значение от 1 до 100"))
			return
		}
		limit = parsedLimit
	}
	p, e := s.messageService.History(r.Context(), id, chatID, r.URL.Query().Get("before"), limit)
	if e != nil {
		s.respondError(w, e)
		return
	}
	items := make([]dto.MessageResponse, 0, len(p.Items))
	for _, m := range p.Items {
		items = append(items, messageResponse(m))
	}
	writeJSON(w, 200, dto.MessagePageResponse{Items: items, NextCursor: p.NextCursor})
}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	chatID, ok := pathUUID(w, r, "chatId")
	if !ok {
		return
	}

	var in dto.SendMessageRequest
	if !decode(w, r, &in) {
		return
	}
	m, e := s.messageService.Send(r.Context(), id, chatID, in.ClientRequestID, in.Body)
	if e != nil {
		s.respondError(w, e)
		return
	}
	recipients, _ := s.chats.Recipients(r.Context(), m.ChatID)
	payload := mustJSON(map[string]any{
		"type":    "message.created",
		"chat_id": m.ChatID,
		"message": messageResponse(m),
	})
	for _, recipient := range recipients {
		s.hub.Publish(recipient, payload)
	}
	writeJSON(w, 201, messageResponse(m))
}
