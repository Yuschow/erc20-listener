package dto

import (
	"erc20-listener/models"
	"time"
)

type ContractDTO struct {
	ChainID    uint64    `json:"chain_id"`
	Address    string    `json:"address"` // 0x...
	Name       string    `json:"name"`
	Type       string    `json:"type"` // token/bridge/other
	StartBlock uint64    `json:"start_block"`
	Enabled    bool      `json:"enabled"`
	LastError  string    `json:"last_error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateContractRequestDTO struct {
	ChainID    uint64 `json:"chain_id" binding:"required"`
	Address    string `json:"address" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Type       string `json:"type" binding:"required"`
	StartBlock uint64 `json:"start_block" binding:"required"`
	Enabled    bool   `json:"enabled" binding:"required"`
}

func FromContractModel(m models.Contract) ContractDTO {
	return ContractDTO{
		ChainID:    m.ChainID,
		Address:    m.Address,
		Name:       m.Name,
		Type:       m.Type,
		StartBlock: m.StartBlock,
		Enabled:    m.Enabled,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

func ToContractModelCreate(m CreateContractRequestDTO) models.Contract {
	return models.Contract{
		ChainID:    m.ChainID,
		Address:    m.Address,
		Name:       m.Name,
		Type:       m.Type,
		StartBlock: m.StartBlock,
		Enabled:    m.Enabled,
	}
}
