package blockchain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Client wraps the go-ethereum client with convenience methods.
type Client struct {
	eth    *ethclient.Client
	rpcURL string
}

// NewClient creates a new Ethereum client connected to the given RPC URL.
func NewClient(rpcURL string) (*Client, error) {
	eth, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %w", err)
	}

	return &Client{
		eth:    eth,
		rpcURL: rpcURL,
	}, nil
}

// Close closes the underlying Ethereum client connection.
func (c *Client) Close() {
	c.eth.Close()
}

// ChainID returns the chain ID of the connected network.
func (c *Client) ChainID(ctx context.Context) (*big.Int, error) {
	return c.eth.ChainID(ctx)
}

// LatestBlock returns the latest block number.
func (c *Client) LatestBlock(ctx context.Context) (uint64, error) {
	block, err := c.eth.BlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get latest block: %w", err)
	}
	return block, nil
}

// GetBalance returns the ETH balance of an address in Wei.
func (c *Client) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)
	balance, err := c.eth.BalanceAt(ctx, addr, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance for %s: %w", address, err)
	}
	return balance, nil
}

// GetGasPrice returns the current suggested gas price in Wei.
func (c *Client) GetGasPrice(ctx context.Context) (*big.Int, error) {
	gasPrice, err := c.eth.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}
	return gasPrice, nil
}

// GetTransactionReceipt returns the receipt for a transaction hash.
func (c *Client) GetTransactionReceipt(ctx context.Context, txHash string) (*types.Receipt, error) {
	hash := common.HexToHash(txHash)
	receipt, err := c.eth.TransactionReceipt(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx receipt for %s: %w", txHash, err)
	}
	return receipt, nil
}

// GetTransaction returns the transaction details for a hash.
func (c *Client) GetTransaction(ctx context.Context, txHash string) (*types.Transaction, bool, error) {
	hash := common.HexToHash(txHash)
	return c.eth.TransactionByHash(ctx, hash)
}

// SendTransaction broadcasts a signed transaction to the network.
func (c *Client) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	return c.eth.SendTransaction(ctx, tx)
}

// PendingNonce returns the next nonce for an address.
func (c *Client) PendingNonce(ctx context.Context, address string) (uint64, error) {
	addr := common.HexToAddress(address)
	return c.eth.PendingNonceAt(ctx, addr)
}

// EthClient returns the underlying go-ethereum client for advanced operations.
func (c *Client) EthClient() *ethclient.Client {
	return c.eth
}

// WeiToETH converts Wei to ETH as a float string.
func WeiToETH(wei *big.Int) string {
	f := new(big.Float).SetInt(wei)
	ethValue := new(big.Float).Quo(f, big.NewFloat(1e18))
	return ethValue.Text('f', 6)
}

// ETHToWei converts ETH (as string) to Wei.
func ETHToWei(ethAmount string) (*big.Int, error) {
	f, ok := new(big.Float).SetString(ethAmount)
	if !ok {
		return nil, fmt.Errorf("invalid ETH amount: %s", ethAmount)
	}
	weiFloat := new(big.Float).Mul(f, big.NewFloat(1e18))
	wei, _ := weiFloat.Int(nil)
	return wei, nil
}
