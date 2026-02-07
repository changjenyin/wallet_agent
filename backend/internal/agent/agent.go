package agent

import (
	"context"
	"fmt"
	"sync"

	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
	"github.com/changjenyin/wallet_agent/backend/internal/tools"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/googleai"
	langtools "github.com/tmc/langchaingo/tools"
)

// Agent wraps the LangChainGo agent with blockchain tools.
type Agent struct {
	executor *agents.Executor
	mu       sync.RWMutex
	sessions map[string][]string // session_id -> conversation history
}

// New creates a new AI agent with blockchain tools registered.
func New(geminiAPIKey string, ethClient *blockchain.Client, walletMgr *blockchain.WalletManager) (*Agent, error) {
	// Initialize Gemini LLM
	llm, err := googleai.New(context.Background(),
		googleai.WithAPIKey(geminiAPIKey),
		googleai.WithDefaultModel("gemini-2.0-flash"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Gemini LLM: %w", err)
	}

	// Create blockchain tools
	agentTools := []langtools.Tool{
		tools.NewCreateWalletTool(walletMgr),
		tools.NewGetBalanceTool(ethClient),
		tools.NewSendETHTool(ethClient, walletMgr),
		tools.NewGetTxStatusTool(ethClient),
		tools.NewGetGasPriceTool(ethClient),
	}

	// Create the agent executor with tools
	executor, err := agents.Initialize(
		llm,
		agentTools,
		agents.ZeroShotReactDescription,
		agents.WithMaxIterations(5),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize agent: %w", err)
	}

	return &Agent{
		executor: executor,
		sessions: make(map[string][]string),
	}, nil
}

// Chat sends a message to the AI agent and returns the response.
func (a *Agent) Chat(ctx context.Context, sessionID, message string) (string, error) {
	// Build prompt with system context
	prompt := SystemPrompt + "\n\nUser: " + message

	// Run the agent
	result, err := chains.Run(ctx, a.executor, prompt)
	if err != nil {
		return "", fmt.Errorf("agent execution failed: %w", err)
	}

	// Store in session history
	a.mu.Lock()
	if sessionID != "" {
		a.sessions[sessionID] = append(a.sessions[sessionID], message, result)
	}
	a.mu.Unlock()

	return result, nil
}
