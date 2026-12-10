package httptransport

import (
	"errors"
	"net/http"

	"study-social/backend/internal/dto"
	"study-social/backend/internal/service"
)

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in dto.RegisterRequest
	if !decode(w, r, &in) {
		return
	}
	u, token, err := s.auth.Register(r.Context(), in.Nickname, in.DisplayName, in.Password)
	if err != nil {
		s.respondError(w, err)
		return
	}
	s.setCookie(w, token)
	writeJSON(w, 201, toUser(u))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in dto.LoginRequest
	if !decode(w, r, &in) {
		return
	}
	u, token, err := s.auth.Login(r.Context(), in.Nickname, in.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid credentials")
			return
		}
		s.respondError(w, err)
		return
	}
	s.setCookie(w, token)
	writeJSON(w, 200, toUser(u))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(s.cfg.CookieName)
	if err != nil {
		writeError(w, 401, "unauthorized", "authentication required")
		return
	}
	if err = s.auth.Logout(r.Context(), c.Value); err != nil {
		s.internal(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.cfg.CookieName, Value: "", Path: "/", Domain: s.cfg.CookieDomain,
		MaxAge: -1, HttpOnly: true, Secure: s.cfg.SecureCookie, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(204)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized", "authentication required")
		return
	}
	u, err := s.profiles.GetOwn(r.Context(), id)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, 200, toUser(u))
}
