package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/changjenyin/wallet_agent/backend/internal/agent"
	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
	"github.com/go-chi/chi/v5"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	ethClient *blockchain.Client
	walletMgr *blockchain.WalletManager
	aiAgent   *agent.Agent
}

// NewHandler creates a new Handler with the given dependencies.
func NewHandler(ethClient *blockchain.Client, walletMgr *blockchain.WalletManager, aiAgent *agent.Agent) *Handler {
	return &Handler{
		ethClient: ethClient,
		walletMgr: walletMgr,
		aiAgent:   aiAgent,
	}
}

// ChatRequest is the request body for the chat endpoint.
type ChatRequest struct {
	Message   string `json:"message"`
	SessionID string `json:"session_id"`
}

// ChatResponse is the response body for the chat endpoint.
type ChatResponse struct {
	Reply string      `json:"reply"`
	Data  interface{} `json:"data,omitempty"`
}

// HealthResponse is the response body for the health endpoint.
type HealthResponse struct {
	Status      string `json:"status"`
	Chain       string `json:"chain"`
	ChainID     int64  `json:"chain_id"`
	LatestBlock uint64 `json:"latest_block"`
	AgentReady  bool   `json:"agent_ready"`
}

// WalletResponse is the response body for wallet endpoints.
type WalletResponse struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
	Unit    string `json:"unit"`
	Network string `json:"network"`
	Message string `json:"message,omitempty"`
}

// TxResponse is the response body for transaction endpoints.
type TxResponse struct {
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	Unit        string `json:"unit"`
	Status      string `json:"status"`
	BlockNumber uint64 `json:"block_number"`
	GasUsed     string `json:"gas_used"`
}

// Health handles GET /api/health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp := HealthResponse{
		Status:     "ok",
		Chain:      "sepolia",
		AgentReady: h.aiAgent != nil,
	}

	// Try to get chain info
	if chainID, err := h.ethClient.ChainID(ctx); err == nil {
		resp.ChainID = chainID.Int64()
	}
	if block, err := h.ethClient.LatestBlock(ctx); err == nil {
		resp.LatestBlock = block
	}

	writeJSON(w, http.StatusOK, resp)
}

// Chat handles POST /api/chat
func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Message == "" {
		writeError(w, http.StatusBadRequest, "Message is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	reply, err := h.aiAgent.Chat(ctx, req.SessionID, req.Message)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Agent error: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ChatResponse{
		Reply: reply,
	})
}

// GetWallet handles GET /api/wallet
func (h *Handler) GetWallet(w http.ResponseWriter, r *http.Request) {
	address := h.walletMgr.GetPrimaryAddress()
	if address == "" {
		writeJSON(w, http.StatusOK, WalletResponse{
			Message: "No wallet created yet. Use POST /api/wallet/create to create one.",
			Network: "sepolia",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	balanceWei, err := h.ethClient.GetBalance(ctx, address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get balance: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, WalletResponse{
		Address: address,
		Balance: blockchain.WeiToETH(balanceWei),
		Unit:    "ETH",
		Network: "sepolia",
	})
}

// CreateWallet handles POST /api/wallet/create
func (h *Handler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	address, err := h.walletMgr.CreateWallet()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create wallet: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, WalletResponse{
		Address: address,
		Balance: "0.000000",
		Unit:    "ETH",
		Network: "sepolia",
		Message: "New wallet created. Fund it with Sepolia ETH from https://sepoliafaucet.com/",
	})
}

// GetTransaction handles GET /api/tx/{hash}
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	txHash := chi.URLParam(r, "hash")
	if txHash == "" {
		writeError(w, http.StatusBadRequest, "Transaction hash is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	receipt, err := h.ethClient.GetTransactionReceipt(ctx, txHash)
	if err != nil {
		writeError(w, http.StatusNotFound, "Transaction not found: "+err.Error())
		return
	}

	status := "pending"
	if receipt.Status == 1 {
		status = "confirmed"
	} else if receipt.Status == 0 {
		status = "failed"
	}

	writeJSON(w, http.StatusOK, TxResponse{
		Hash:        txHash,
		Status:      status,
		BlockNumber: receipt.BlockNumber.Uint64(),
		GasUsed:     fmt.Sprintf("%d", receipt.GasUsed),
	})
}

// Helper functions

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
