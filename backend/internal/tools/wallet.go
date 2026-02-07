package tools

import (
	"context"
	"fmt"

	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
)

// CreateWalletTool creates a new Ethereum wallet.
type CreateWalletTool struct {
	walletMgr *blockchain.WalletManager
}

// NewCreateWalletTool creates a new CreateWalletTool.
func NewCreateWalletTool(walletMgr *blockchain.WalletManager) *CreateWalletTool {
	return &CreateWalletTool{walletMgr: walletMgr}
}

func (t *CreateWalletTool) Name() string {
	return "create_wallet"
}

func (t *CreateWalletTool) Description() string {
	return "Create a new Ethereum wallet. Returns the wallet address. No input required."
}

func (t *CreateWalletTool) Call(ctx context.Context, input string) (string, error) {
	address, err := t.walletMgr.CreateWallet()
	if err != nil {
		return "", fmt.Errorf("failed to create wallet: %w", err)
	}
	return fmt.Sprintf("New wallet created successfully. Address: %s. Fund it with Sepolia ETH from https://sepoliafaucet.com/", address), nil
}

// GetBalanceTool queries the ETH balance of an address.
type GetBalanceTool struct {
	ethClient *blockchain.Client
}

// NewGetBalanceTool creates a new GetBalanceTool.
func NewGetBalanceTool(ethClient *blockchain.Client) *GetBalanceTool {
	return &GetBalanceTool{ethClient: ethClient}
}

func (t *GetBalanceTool) Name() string {
	return "get_balance"
}

func (t *GetBalanceTool) Description() string {
	return "Get the ETH balance of an Ethereum address on Sepolia testnet. Input should be an Ethereum address starting with 0x."
}

func (t *GetBalanceTool) Call(ctx context.Context, input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("address is required")
	}

	balance, err := t.ethClient.GetBalance(ctx, input)
	if err != nil {
		return "", fmt.Errorf("failed to get balance: %w", err)
	}

	ethBalance := blockchain.WeiToETH(balance)
	return fmt.Sprintf("Address %s has a balance of %s ETH on Sepolia testnet.", input, ethBalance), nil
}
