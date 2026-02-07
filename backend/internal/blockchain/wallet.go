package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// WalletManager manages server-side Ethereum wallets (in-memory).
// WARNING: This is for learning/testnet only. Never store real private keys in memory.
type WalletManager struct {
	mu      sync.RWMutex
	wallets map[string]*ecdsa.PrivateKey // address -> private key
	primary string                       // primary wallet address
}

// NewWalletManager creates a new wallet manager.
func NewWalletManager() *WalletManager {
	return &WalletManager{
		wallets: make(map[string]*ecdsa.PrivateKey),
	}
}

// CreateWallet generates a new Ethereum wallet and returns the address.
func (wm *WalletManager) CreateWallet() (string, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return "", fmt.Errorf("failed to generate key: %w", err)
	}

	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()

	wm.mu.Lock()
	defer wm.mu.Unlock()

	wm.wallets[address] = privateKey

	// Set as primary if it's the first wallet
	if wm.primary == "" {
		wm.primary = address
	}

	return address, nil
}

// GetPrimaryAddress returns the primary wallet address.
func (wm *WalletManager) GetPrimaryAddress() string {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	return wm.primary
}

// ListAddresses returns all managed wallet addresses.
func (wm *WalletManager) ListAddresses() []string {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	addresses := make([]string, 0, len(wm.wallets))
	for addr := range wm.wallets {
		addresses = append(addresses, addr)
	}
	return addresses
}

// SignAndSendTransaction creates, signs, and sends an ETH transfer transaction.
func (wm *WalletManager) SignAndSendTransaction(
	ctx context.Context,
	client *Client,
	fromAddress string,
	toAddress string,
	amountWei *big.Int,
) (string, error) {
	wm.mu.RLock()
	privateKey, exists := wm.wallets[fromAddress]
	wm.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("wallet %s not found", fromAddress)
	}

	// Get chain ID
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Get nonce
	nonce, err := client.PendingNonce(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	// Get gas price
	gasPrice, err := client.GetGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get gas price: %w", err)
	}

	// Create transaction
	to := common.HexToAddress(toAddress)
	tx := types.NewTransaction(
		nonce,
		to,
		amountWei,
		21000, // Standard ETH transfer gas limit
		gasPrice,
		nil, // No data for simple transfer
	)

	// Sign transaction
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign transaction: %w", err)
	}

	// Send transaction
	if err := client.SendTransaction(ctx, signedTx); err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return signedTx.Hash().Hex(), nil
}
