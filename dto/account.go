package dto

import "erc20-listener/models"

type UserAddressDTO struct {
	ID        uint64 `json:"id"`
	UserID    uint64 `json:"user_id"`
	ChainID   uint64 `json:"chain_id"`
	Address   string `json:"address"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type CreateUserAddressRequest struct {
	UserID  uint64 `json:"user_id" binding:"required"`
	ChainID uint64 `json:"chain_id" binding:"required"`
	Address string `json:"address" binding:"required,eth_addr"`
}

type UserBalanceDTO struct {
	ID        uint64 `json:"id"`
	UserID    uint64 `json:"user_id"`
	TokenID   uint64 `json:"token_id"`
	Balance   string `json:"balance"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type BalanceChangeDTO struct {
	ID          uint64 `json:"id"`
	UserID      uint64 `json:"user_id"`
	TokenID     uint64 `json:"token_id"`
	Delta       string `json:"delta"`
	BlockNumber uint64 `json:"block_number"`
	TxHash      string `json:"tx_hash"`
	LogIndex    uint   `json:"log_index"`
	Reason      string `json:"reason"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

type ListPageRequest struct {
	Page int `form:"page,default=1" binding:"gte=1"`
	Size int `form:"size,default=20" binding:"gte=1,lte=100"`
}

type ListPageResponse struct {
	Items      interface{} `json:"items"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
	HasNext    bool        `json:"has_next"`
	HasPrev    bool        `json:"has_prev"`
}

func FromUserAddressModel(m models.UserAddress) UserAddressDTO {
	return UserAddressDTO{
		ID:        uint64(m.ID),
		UserID:    uint64(m.UserID),
		ChainID:   m.ChainID,
		Address:   m.Address,
		CreatedAt: m.CreatedAt.Unix(),
		UpdatedAt: m.UpdatedAt.Unix(),
	}
}

func FromUserBalanceModel(m models.UserBalance) UserBalanceDTO {
	return UserBalanceDTO{
		ID:        uint64(m.ID),
		UserID:    uint64(m.UserID),
		TokenID:   uint64(m.TokenID),
		Balance:   m.Balance,
		CreatedAt: m.CreatedAt.Unix(),
		UpdatedAt: m.UpdatedAt.Unix(),
	}
}

func FromBalanceChangeModel(m models.BalanceChange) BalanceChangeDTO {
	return BalanceChangeDTO{
		ID:          uint64(m.ID),
		UserID:      uint64(m.UserID),
		TokenID:     uint64(m.TokenID),
		Delta:       m.Delta,
		BlockNumber: m.BlockNumber,
		TxHash:      m.TxHash,
		LogIndex:    m.LogIndex,
		Reason:      m.Reason,
		CreatedAt:   m.CreatedAt.Unix(),
		UpdatedAt:   m.UpdatedAt.Unix(),
	}
}

func ToUserAddressModelCreate(req CreateUserAddressRequest) models.UserAddress {
	return models.UserAddress{
		UserID:  uint(req.UserID),
		ChainID: req.ChainID,
		Address: req.Address,
	}
}
