package httptransport

import (
	"net/http"
	"time"

	"study-social/backend/internal/dto"
)

func (s *Server) listChats(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	v, e := s.chats.List(r.Context(), id)
	if e != nil {
		s.internal(w, e)
		return
	}
	out := make([]dto.ChatResponse, 0, len(v))
	for _, c := range v {
		out = append(out, chatResponse(c))
	}
	writeJSON(w, 200, out)
}

func (s *Server) listMembers(w http.ResponseWriter, r *http.Request) {
	userID, _ := userID(r.Context())
	chatID, ok := pathUUID(w, r, "chatId")
	if !ok {
		return
	}

	members, err := s.chats.ListMembers(r.Context(), userID, chatID)
	if err != nil {
		s.respondError(w, err)
		return
	}

	response := make([]dto.ChatMemberResponse, 0, len(members))
	for _, member := range members {
		response = append(response, dto.ChatMemberResponse{
			UserID:      member.UserID,
			Nickname:    member.Nickname,
			DisplayName: member.DisplayName,
			Role:        member.Role,
			JoinedAt:    member.JoinedAt.Format(time.RFC3339Nano),
		})
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) direct(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	var in dto.DirectChatRequest
	if !decode(w, r, &in) {
		return
	}
	c, e := s.chats.OpenDirect(r.Context(), id, in.Nickname)
	if e != nil {
		s.respondError(w, e)
		return
	}
	writeJSON(w, 200, chatResponse(c))
}

func (s *Server) group(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	var in dto.CreateGroupRequest
	if !decode(w, r, &in) {
		return
	}
	c, e := s.chats.CreateGroup(r.Context(), id, in.Title, in.Members)
	if e != nil {
		s.respondError(w, e)
		return
	}
	writeJSON(w, 201, chatResponse(c))
}

func (s *Server) addMember(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	chatID, ok := pathUUID(w, r, "chatId")
	if !ok {
		return
	}

	var in dto.AddMemberRequest
	if !decode(w, r, &in) {
		return
	}
	e := s.chats.AddMember(r.Context(), id, chatID, in.Nickname)
	if e != nil {
		s.respondError(w, e)
		return
	}
	memberID, err := s.chats.UserIDByNickname(r.Context(), in.Nickname)
	if err == nil {
		s.publishChatEvent(r.Context(), chatID, "chat.member_added", memberID)
	}
	w.WriteHeader(204)
}

func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	chatID, ok := pathUUID(w, r, "chatId")
	if !ok {
		return
	}
	targetUserID, ok := pathUUID(w, r, "userId")
	if !ok {
		return
	}

	e := s.chats.RemoveMember(r.Context(), id, chatID, targetUserID)
	if e != nil {
		s.respondError(w, e)
		return
	}
	s.hub.Publish(targetUserID, mustJSON(map[string]string{"type": "chat.member_removed", "chat_id": chatID}))
	w.WriteHeader(204)
}
