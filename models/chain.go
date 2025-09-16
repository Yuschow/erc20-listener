package models

import (
	"time"

	"gorm.io/gorm"
)

type Chain struct {
	gorm.Model // 含 ID, CreatedAt, UpdatedAt, DeletedAt

	Key              string `gorm:"uniqueIndex;size:64;not null"` // 如 "eth-mainnet"
	Name             string `gorm:"size:64;not null"`             // 展示名
	Type             string `gorm:"size:16;default:evm;not null"` // 链类型：evm/...
	ChainID          uint64 `gorm:"uniqueIndex;not null"`         // EIP-155
	GenesisBlockHash string `gorm:"size:66"`                      // 0x + 64
	Symbol           string `gorm:"size:16"`                      // 原生币符号
	NativeDecimals   int    `gorm:"default:18"`

	// 默认主用 RPC（可用子表维护多端点）
	RPCHTTP string `gorm:"size:256"`
	RPCWS   string `gorm:"size:256"`

	// 索引游标与共识
	StartBlock      uint64 `gorm:"default:0"`
	CursorLatest    uint64 `gorm:"index"` // 已处理到
	CursorConfirmed uint64 `gorm:"index"` // 已确认
	Finality        int    `gorm:"default:6"`
	ReorgDepth      uint   `gorm:"default:12"`
	Enabled         bool   `gorm:"default:true;index"`

	LastIndexedAt *time.Time
	LastError     string `gorm:"size:512"`
}
