package service

import (
	"context"
	"errors"
	"time"

	"erc20-listener/chain"
	"erc20-listener/models"

	"gorm.io/gorm"
)

type ChainService interface {
	List(ctx context.Context) ([]models.Chain, error)
	Create(ctx context.Context, c *models.Chain) error
	CreateAndVerify(ctx context.Context, c *models.Chain) error
}

type chainService struct {
	db *gorm.DB
}

func NewChainService(db *gorm.DB) ChainService {
	return &chainService{db: db}
}

func (s *chainService) List(ctx context.Context) ([]models.Chain, error) {
	var list []models.Chain
	if err := s.db.WithContext(ctx).Order("id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *chainService) Create(ctx context.Context, c *models.Chain) error {
	return s.db.WithContext(ctx).Create(c).Error
}

func (s *chainService) CreateAndVerify(ctx context.Context, c *models.Chain) error {
	// 若提供了 RPC，取链元信息并校验/补全
	rpcURL := c.RPCHTTP
	if rpcURL == "" {
		rpcURL = c.RPCWS
	}
	if rpcURL != "" {
		// 设定适度超时
		tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		meta, err := chain.FetchMeta(tctx, rpcURL)
		if err != nil {
			return err
		}
		// 校验 chain_id 一致性
		if c.ChainID != 0 && c.ChainID != meta.ChainID {
			return errors.New("chain_id mismatch with RPC")
		}
		c.ChainID = meta.ChainID
		c.GenesisBlockHash = meta.GenesisBlockHash
	}

	return s.db.WithContext(ctx).Create(c).Error
}
