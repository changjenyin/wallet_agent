package tools

import (
	"context"
	"fmt"

	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
)

// GetGasPriceTool returns the current gas price.
type GetGasPriceTool struct {
	ethClient *blockchain.Client
}

// NewGetGasPriceTool creates a new GetGasPriceTool.
func NewGetGasPriceTool(ethClient *blockchain.Client) *GetGasPriceTool {
	return &GetGasPriceTool{ethClient: ethClient}
}

func (t *GetGasPriceTool) Name() string {
	return "get_gas_price"
}

func (t *GetGasPriceTool) Description() string {
	return "Get the current gas price on the Ethereum Sepolia network. No input required."
}

func (t *GetGasPriceTool) Call(ctx context.Context, input string) (string, error) {
	gasPrice, err := t.ethClient.GetGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get gas price: %w", err)
	}

	// Convert to Gwei (1 Gwei = 10^9 Wei)
	gwei := gasPrice.Int64() / 1_000_000_000

	return fmt.Sprintf("Current gas price: %d Gwei (%s Wei). A standard ETH transfer costs approximately %d Gwei * 21000 gas = %d Gwei total.",
		gwei, gasPrice.String(), gwei, gwei*21000), nil
}
