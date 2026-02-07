package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/changjenyin/wallet_agent/backend/internal/agent"
	"github.com/changjenyin/wallet_agent/backend/internal/api"
	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
	"github.com/changjenyin/wallet_agent/backend/internal/config"
)

func main() {
	// Load configuration from environment variables
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Ethereum client
	ethClient, err := blockchain.NewClient(cfg.AlchemyRPCURL)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum: %v", err)
	}
	defer ethClient.Close()

	log.Println("Connected to Ethereum network")

	// Initialize wallet manager
	walletMgr := blockchain.NewWalletManager()

	// Initialize AI agent
	aiAgent, err := agent.New(cfg.GeminiAPIKey, ethClient, walletMgr)
	if err != nil {
		log.Fatalf("Failed to initialize AI agent: %v", err)
	}

	log.Println("AI agent initialized")

	// Set up HTTP router
	router := api.NewRouter(cfg, ethClient, walletMgr, aiAgent)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second, // Longer for AI agent responses
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited cleanly")
}
