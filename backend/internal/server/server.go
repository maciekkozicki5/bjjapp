package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"rolldex/backend/internal/auth"
	"rolldex/backend/internal/catalog"
	"rolldex/backend/internal/config"
	"rolldex/backend/internal/gameplan"
	"rolldex/backend/internal/middleware"
	"rolldex/backend/internal/training"
	"rolldex/backend/pkg/token"
)

type Server struct {
	httpServer *http.Server
}

type Dependencies struct {
	AuthHandler     *auth.Handler
	CatalogHandler  *catalog.Handler
	TrainingHandler *training.Handler
	GameplanHandler *gameplan.Handler
	Tokens          *token.Manager
	Cfg             *config.Config
}

func New(deps Dependencies) *Server {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Public routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", deps.AuthHandler.Register)
		r.Post("/login", deps.AuthHandler.Login)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(deps.Tokens))

		// Catalog
		r.Get("/positions", deps.CatalogHandler.ListPositions)
		r.Get("/techniques", deps.CatalogHandler.ListTechniques)
		r.Get("/techniques/search", deps.GameplanHandler.SearchTechniques)

		// Training
		r.Route("/sessions", func(r chi.Router) {
			r.Post("/", deps.TrainingHandler.CreateSession)
			r.Get("/", deps.TrainingHandler.ListSessions)
			r.Get("/{id}", deps.TrainingHandler.GetSession)
			r.Post("/{id}/entries", deps.TrainingHandler.CreateEntry)
		})

		r.Route("/partners", func(r chi.Router) {
			r.Post("/", deps.TrainingHandler.CreatePartner)
			r.Get("/", deps.TrainingHandler.ListPartners)
		})

		// Gameplans
		r.Route("/gameplans", func(r chi.Router) {
			r.Post("/", deps.GameplanHandler.CreateGameplan)
			r.Get("/", deps.GameplanHandler.ListGameplans)
			r.Get("/{id}", deps.GameplanHandler.GetGameplan)
			r.Post("/{id}/nodes", deps.GameplanHandler.AddNode)
			r.Delete("/{id}/nodes/{node_id}", deps.GameplanHandler.DeleteNode)
		})
	})

	return &Server{
		httpServer: &http.Server{
			Addr:         fmt.Sprintf(":%s", deps.Cfg.Server.Port),
			Handler:      r,
			ReadTimeout:  deps.Cfg.Server.ReadTimeout,
			WriteTimeout: deps.Cfg.Server.WriteTimeout,
		},
	}
}

func (s *Server) Start() error {
	slog.Info("server starting", "addr", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	slog.Info("server shutting down")
	return s.httpServer.Shutdown(ctx)
}
