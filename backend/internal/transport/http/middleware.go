package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"study-social/backend/internal/domain"
	"study-social/backend/internal/dto"

	"github.com/jackc/pgx/v5/pgtype"
)

type ctxKey string

const userKey ctxKey = "user"

func userID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userKey).(string)
	return id, ok
}

func (s *Server) authn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, e := r.Cookie(s.cfg.CookieName)
		if e != nil {
			writeError(w, 401, "unauthorized", "authentication required")
			return
		}
		id, e := s.auth.Authenticate(r.Context(), c.Value)
		if e != nil {
			if errors.Is(e, domain.ErrUnauthorized) {
				writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
				return
			}
			s.internal(w, e)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, id)))
	}
}

func (s *Server) setCookie(w http.ResponseWriter, v string) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cfg.CookieName, Value: v, Path: "/", Domain: s.cfg.CookieDomain,
		HttpOnly: true, Secure: s.cfg.SecureCookie, SameSite: http.SameSiteLaxMode,
		MaxAge: int((7 * 24 * time.Hour).Seconds()),
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == s.cfg.AllowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		}

		if origin != "" && origin != s.cfg.AllowedOrigin {
			writeError(w, 403, "forbidden", "origin not allowed")
			return
		}

		if r.Method == http.MethodOptions {
			if origin != s.cfg.AllowedOrigin {
				writeError(w, http.StatusForbidden, "forbidden", "origin required")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		isReadOnly := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !isReadOnly && origin != s.cfg.AllowedOrigin {
			writeError(w, http.StatusForbidden, "forbidden", "allowed origin required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		writeValidationError(w, fmt.Errorf("body: %w", err))
		return false
	}

	if err := d.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = errors.New("запрос должен содержать только один JSON-объект")
		}
		writeValidationError(w, fmt.Errorf("body: %w", err))
		return false
	}

	if validator, ok := v.(dto.Validator); ok {
		if err := validator.Validate(); err != nil {
			writeValidationError(w, err)
			return false
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: dto.ErrorBody{Code: code, Message: message}})
}

func writeValidationError(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, "validation_error", err.Error())
}

func pathUUID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	value := r.PathValue(name)
	var id pgtype.UUID
	if err := id.Scan(value); err != nil {
		writeValidationError(w, fmt.Errorf("%s: expected UUID", name))
		return "", false
	}
	return value, true
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	s.log.Error("request failed", "error", err)
	writeError(w, 500, "internal_error", "internal server error")
}

func (s *Server) respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
	case errors.Is(err, domain.ErrInvalidCursor):
		writeError(w, http.StatusBadRequest, "validation_error", "before: некорректный курсор истории")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "operation is not allowed")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "resource conflicts with existing data")
	default:
		s.internal(w, err)
	}
}

func toUser(u domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:                u.ID,
		Nickname:          u.Nickname,
		DisplayName:       u.DisplayName,
		About:             u.About,
		ProfileVisibility: string(u.Visibility),
	}
}

func chatResponse(chat domain.Chat) dto.ChatResponse {
	return dto.ChatResponse{
		ID:              chat.ID,
		Kind:            string(chat.Kind),
		Title:           chat.Title,
		OwnerID:         chat.OwnerID,
		PeerNickname:    chat.PeerNickname,
		PeerDisplayName: chat.PeerDisplayName,
		CreatedAt:       chat.CreatedAt.Format(time.RFC3339Nano),
	}
}

func messageResponse(message domain.Message) dto.MessageResponse {
	return dto.MessageResponse{
		ID:        message.ID,
		ChatID:    message.ChatID,
		SenderID:  message.SenderID,
		Body:      message.Body,
		CreatedAt: message.CreatedAt.Format(time.RFC3339Nano),
	}
}
