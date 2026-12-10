package httptransport

import (
	"net/http"

	"study-social/backend/internal/dto"
)

func (s *Server) patchProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	var in dto.ProfilePatchRequest
	if !decode(w, r, &in) {
		return
	}
	u, e := s.profiles.Update(r.Context(), id, in.DisplayName, in.About, in.Visibility)
	if e != nil {
		s.respondError(w, e)
		return
	}
	writeJSON(w, 200, toUser(u))
}

func (s *Server) findUser(w http.ResponseWriter, r *http.Request) {
	id, _ := userID(r.Context())
	lookup := dto.UserLookupRequest{Nickname: r.PathValue("nickname")}
	if err := lookup.Validate(); err != nil {
		writeValidationError(w, err)
		return
	}
	u, e := s.profiles.FindByNickname(r.Context(), id, lookup.Nickname)
	if e != nil {
		s.respondError(w, e)
		return
	}
	writeJSON(w, 200, toUser(u))
}

func (s *Server) findPublicUser(w http.ResponseWriter, r *http.Request) {
	lookup := dto.UserLookupRequest{Nickname: r.PathValue("nickname")}
	if err := lookup.Validate(); err != nil {
		writeValidationError(w, err)
		return
	}
	u, err := s.profiles.FindPublicByNickname(r.Context(), lookup.Nickname)
	if err != nil {
		s.respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.PublicUserResponse{
		Nickname:    u.Nickname,
		DisplayName: u.DisplayName,
		About:       u.About,
	})
}
