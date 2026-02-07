package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/changjenyin/wallet_agent/backend/internal/blockchain"
)

// SendETHTool sends ETH from the server-managed wallet.
type SendETHTool struct {
	ethClient *blockchain.Client
	walletMgr *blockchain.WalletManager
}

// NewSendETHTool creates a new SendETHTool.
func NewSendETHTool(ethClient *blockchain.Client, walletMgr *blockchain.WalletManager) *SendETHTool {
	return &SendETHTool{
		ethClient: ethClient,
		walletMgr: walletMgr,
	}
}

func (t *SendETHTool) Name() string {
	return "send_eth"
}

func (t *SendETHTool) Description() string {
	return `Send ETH from the server wallet to another address. Input should be JSON: {"to": "0x...", "amount": "0.01"} where amount is in ETH.`
}

// sendETHInput is the expected input format for the send_eth tool.
type sendETHInput struct {
	To     string `json:"to"`
	Amount string `json:"amount"`
}

func (t *SendETHTool) Call(ctx context.Context, input string) (string, error) {
	var req sendETHInput
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("invalid input, expected JSON with 'to' and 'amount' fields: %w", err)
	}

	if req.To == "" || req.Amount == "" {
		return "", fmt.Errorf("both 'to' address and 'amount' are required")
	}

	fromAddress := t.walletMgr.GetPrimaryAddress()
	if fromAddress == "" {
		return "", fmt.Errorf("no server wallet available. Create one first using create_wallet")
	}

	amountWei, err := blockchain.ETHToWei(req.Amount)
	if err != nil {
		return "", fmt.Errorf("invalid amount: %w", err)
	}

	txHash, err := t.walletMgr.SignAndSendTransaction(ctx, t.ethClient, fromAddress, req.To, amountWei)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return fmt.Sprintf("Transaction sent successfully!\nFrom: %s\nTo: %s\nAmount: %s ETH\nTx Hash: %s\nView on Etherscan: https://sepolia.etherscan.io/tx/%s",
		fromAddress, req.To, req.Amount, txHash, txHash), nil
}

// GetTxStatusTool checks the status of a transaction.
type GetTxStatusTool struct {
	ethClient *blockchain.Client
}

// NewGetTxStatusTool creates a new GetTxStatusTool.
func NewGetTxStatusTool(ethClient *blockchain.Client) *GetTxStatusTool {
	return &GetTxStatusTool{ethClient: ethClient}
}

func (t *GetTxStatusTool) Name() string {
	return "get_tx_status"
}

func (t *GetTxStatusTool) Description() string {
	return "Check the status of an Ethereum transaction. Input should be a transaction hash starting with 0x."
}

func (t *GetTxStatusTool) Call(ctx context.Context, input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("transaction hash is required")
	}

	receipt, err := t.ethClient.GetTransactionReceipt(ctx, input)
	if err != nil {
		return fmt.Sprintf("Transaction %s is still pending or not found.", input), nil
	}

	status := "confirmed"
	if receipt.Status == 0 {
		status = "failed"
	}

	return fmt.Sprintf("Transaction %s:\nStatus: %s\nBlock: %d\nGas Used: %d\nView on Etherscan: https://sepolia.etherscan.io/tx/%s",
		input, status, receipt.BlockNumber.Uint64(), receipt.GasUsed, input), nil
}
