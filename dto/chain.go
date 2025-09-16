package dto

import (
	"time"

	"erc20-listener/models"
)

type ChainDTO struct {
	ID              uint       `json:"id"`
	Key             string     `json:"key"`
	Name            string     `json:"name"`
	Type            string     `json:"type"`
	ChainID         uint64     `json:"chain_id"`
	RPCHTTP         string     `json:"rpc_http,omitempty"`
	RPCWS           string     `json:"rpc_ws,omitempty"`
	ExplorerURL     string     `json:"explorer_url,omitempty"`
	StartBlock      uint64     `json:"start_block"`
	CursorLatest    uint64     `json:"cursor_latest"`
	CursorConfirmed uint64     `json:"cursor_confirmed"`
	Finality        int        `json:"finality"`
	ReorgDepth      uint       `json:"reorg_depth"`
	Enabled         bool       `json:"enabled"`
	LastIndexedAt   *time.Time `json:"last_indexed_at,omitempty"`
	LastError       string     `json:"last_error,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateChainRequest struct {
	Key        string `json:"key" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Type       string `json:"type" binding:"omitempty"`
	ChainID    uint64 `json:"chain_id" binding:"omitempty"`
	RPCHTTP    string `json:"rpc_http" binding:"omitempty,url"`
	RPCWS      string `json:"rpc_ws" binding:"omitempty,url"`
	StartBlock uint64 `json:"start_block"`
	Finality   int    `json:"finality"`
	ReorgDepth uint   `json:"reorg_depth"`
	Enabled    bool   `json:"enabled"`
}

func FromChainModel(m models.Chain) ChainDTO {
	return ChainDTO{
		ID:              m.ID,
		Key:             m.Key,
		Name:            m.Name,
		Type:            m.Type,
		ChainID:         m.ChainID,
		RPCHTTP:         m.RPCHTTP,
		RPCWS:           m.RPCWS,
		StartBlock:      m.StartBlock,
		CursorLatest:    m.CursorLatest,
		CursorConfirmed: m.CursorConfirmed,
		Finality:        m.Finality,
		ReorgDepth:      m.ReorgDepth,
		Enabled:         m.Enabled,
		LastIndexedAt:   m.LastIndexedAt,
		LastError:       m.LastError,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

func ToChainModelCreate(r CreateChainRequest) models.Chain {
	typ := r.Type
	if typ == "" {
		typ = "evm"
	}
	return models.Chain{
		Key:        r.Key,
		Name:       r.Name,
		Type:       typ,
		ChainID:    r.ChainID,
		RPCHTTP:    r.RPCHTTP,
		RPCWS:      r.RPCWS,
		StartBlock: r.StartBlock,
		Finality:   r.Finality,
		ReorgDepth: r.ReorgDepth,
		Enabled:    r.Enabled,
	}
}
