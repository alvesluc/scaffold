package server

import (
	"database/sql"
	"doce-controle/config"
	"doce-controle/internal/handler"
	"doce-controle/internal/infra/email"
	"doce-controle/internal/infra/google"
	"doce-controle/internal/infra/token"
	"doce-controle/internal/middleware"
	"doce-controle/internal/repository"
	"doce-controle/internal/service"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	addr string
	db   *sql.DB
}

func NewServer(addr string, db *sql.DB) *Server {
	if addr[0] != ':' {
		addr = ":" + addr
	}

	return &Server{
		addr: addr,
		db:   db,
	}
}

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(30 * time.Second))

	userRepository := repository.NewUserRepository(s.db)
	sessionRepository := repository.NewSessionRepository(s.db)
	passwordResetRepository := repository.NewPasswordResetRepository(s.db)

	jwt := token.NewJWTGenerator(config.Envs.JWTSecret, "doce-controle-api")

	googleScopes := strings.Split(config.Envs.GoogleScopes, ",")
	googleOAuth := google.NewGoogleOAuthClient(
		config.Envs.GoogleClientID,
		config.Envs.GoogleClientSecret,
		config.Envs.GoogleRedirectURL,
		googleScopes,
	)

	consoleEmailSender := email.NewConsoleEmailSender()

	userService := service.NewUserService(
		userRepository,
		sessionRepository,
		passwordResetRepository,
		googleOAuth,
		jwt,
		consoleEmailSender,
	)

	userHandler := handler.NewUserHandler(*userService)

	authMiddleware := middleware.NewAuthMiddleware(jwt, sessionRepository)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/sign-up", userHandler.HandleSignUp)
		r.Post("/sign-in", userHandler.HandleSignIn)
		r.Post("/google-sign-in", userHandler.HandleSignInWithGoogle)
		r.Post("/forgot-password", userHandler.HandleForgotPassword)
		r.Post("/reset-password", userHandler.HandleResetPassword)

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Handle)
			r.Post("/sign-out", userHandler.HandleSignOut)
			r.Get("/active-sessions", userHandler.HandleListSessions)
			r.Post("/revoke-all-sessions", userHandler.HandleRevokeAllSessions)
		})
	})

	return r
}

func (s *Server) Run() error {
	srv := &http.Server{
		Addr:         s.addr,
		Handler:      s.RegisterRoutes(),
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("listening on %s", s.addr)

	return srv.ListenAndServe()
}
