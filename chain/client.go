package chain

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EthClient struct {
	raw *ethclient.Client
}

type Meta struct {
	ChainID          uint64
	GenesisBlockHash string
}

func NewEthClient(ctx context.Context, url string) (*EthClient, error) {
	c, err := ethclient.DialContext(ctx, url)
	if err != nil {
		return nil, err
	}
	return &EthClient{raw: c}, nil
}

func (c *EthClient) Close() {
	if c.raw != nil {
		c.raw.Close()
	}
}

// HealthCheck 简单 ping：获取最新区块号
func (c *EthClient) HealthCheck(ctx context.Context) error {
	_, err := c.raw.BlockNumber(ctx)
	return err
}

// DeadlineCtx 辅助
func DeadlineCtx(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, d)
}

func FetchMeta(ctx context.Context, rpcURL string) (Meta, error) {
	c, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return Meta{}, err
	}
	defer c.Close()

	id, err := c.ChainID(ctx)
	if err != nil {
		return Meta{}, err
	}
	h0, err := c.HeaderByNumber(ctx, big.NewInt(0))
	if err != nil {
		return Meta{}, err
	}
	return Meta{
		ChainID:          id.Uint64(),
		GenesisBlockHash: h0.Hash().Hex(),
	}, nil
}

func (c *EthClient) BlockNumber(ctx context.Context) (uint64, error) {
	blockNumber, err := c.raw.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	return blockNumber, nil
}
func (c *EthClient) FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error) {
	logs, err := c.raw.FilterLogs(ctx, q)
	if err != nil {
		return nil, err
	}
	return logs, nil
}

func ChainIDByRPC(ctx context.Context, rpc string) (*big.Int, error) {
	c, err := ethclient.DialContext(ctx, rpc)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	return c.ChainID(ctx)
}

func HasCode(ctx context.Context, rpc string, addr common.Address) (bool, error) {
	c, err := ethclient.DialContext(ctx, rpc)
	if err != nil {
		return false, err
	}
	defer c.Close()
	code, err := c.CodeAt(ctx, addr, nil)
	if err != nil {
		return false, err
	}
	return len(code) > 0, nil
}
