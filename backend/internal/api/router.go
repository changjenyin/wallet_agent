package api

import (
	"github.com/changjenyin/wallet_agent/backend/internal/agent"
	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
	"github.com/changjenyin/wallet_agent/backend/internal/config"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter creates and configures the HTTP router with all routes.
func NewRouter(cfg *config.Config, ethClient *blockchain.Client, walletMgr *blockchain.WalletManager, aiAgent *agent.Agent) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.CORSOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Initialize handler
	h := NewHandler(ethClient, walletMgr, aiAgent)

	// Routes
	r.Get("/api/health", h.Health)
	r.Post("/api/chat", h.Chat)
	r.Get("/api/wallet", h.GetWallet)
	r.Post("/api/wallet/create", h.CreateWallet)
	r.Get("/api/tx/{hash}", h.GetTransaction)

	return r
}
