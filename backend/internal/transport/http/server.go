package httptransport

import (
	"log/slog"
	"net/http"
	"time"

	"study-social/backend/internal/config"
	"study-social/backend/internal/realtime"
	"study-social/backend/internal/repository/postgres"
	"study-social/backend/internal/service"
)

type Server struct {
	cfg            config.Config
	auth           *service.AuthService
	profiles       *service.ProfileService
	chats          *service.ChatService
	messageService *service.MessageService
	log            *slog.Logger
	mux            *http.ServeMux
	hub            *realtime.Hub
}

func New(cfg config.Config, repo *postgres.Repositories, logger *slog.Logger) *Server {
	server := &Server{
		cfg:            cfg,
		auth:           &service.AuthService{Repo: repo, SessionTTL: 7 * 24 * time.Hour},
		profiles:       service.NewProfileService(repo),
		chats:          service.NewChatService(repo),
		messageService: service.NewMessageService(repo),
		log:            logger,
		mux:            http.NewServeMux(),
		hub:            realtime.New(),
	}
	server.routes()

	return server
}

func (s *Server) Handler() http.Handler {
	return s.cors(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.health)

	s.mux.HandleFunc("POST /api/v1/auth/register", s.register)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.login)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.authn(s.logout))

	s.mux.HandleFunc("GET /api/v1/me", s.authn(s.me))
	s.mux.HandleFunc("PATCH /api/v1/me/profile", s.authn(s.patchProfile))
	s.mux.HandleFunc("GET /api/v1/public/users/{nickname}", s.findPublicUser)
	s.mux.HandleFunc("GET /api/v1/users/by-nickname/{nickname}", s.authn(s.findUser))

	s.mux.HandleFunc("GET /api/v1/chats", s.authn(s.listChats))
	s.mux.HandleFunc("POST /api/v1/chats/direct", s.authn(s.direct))
	s.mux.HandleFunc("POST /api/v1/chats/groups", s.authn(s.group))
	s.mux.HandleFunc("GET /api/v1/chats/{chatId}/members", s.authn(s.listMembers))
	s.mux.HandleFunc("POST /api/v1/chats/{chatId}/members", s.authn(s.addMember))
	s.mux.HandleFunc("DELETE /api/v1/chats/{chatId}/members/{userId}", s.authn(s.removeMember))
	s.mux.HandleFunc("GET /api/v1/chats/{chatId}/messages", s.authn(s.messages))
	s.mux.HandleFunc("POST /api/v1/chats/{chatId}/messages", s.authn(s.sendMessage))

	s.mux.HandleFunc("GET /api/v1/events", s.authn(s.events))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
