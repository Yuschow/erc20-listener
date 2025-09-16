package models

import "gorm.io/gorm"

type TransferEvent struct {
	gorm.Model
	ChainID     uint64 `gorm:"index;uniqueIndex:ux_transfer_event_key"` // 新增：EIP-155
	BlockNumber uint64 `gorm:"index"`
	BlockHash   string `gorm:"size:66"` // 可选：便于排障/回滚
	TxHash      string `gorm:"size:66;index;uniqueIndex:ux_transfer_event_key"`
	LogIndex    uint   `gorm:"index;uniqueIndex:ux_transfer_event_key"`
	Contract    string `gorm:"size:42;index"`
	From        string `gorm:"size:42;index"`
	To          string `gorm:"size:42;index"`
	Value       string `gorm:"size:78"`
	Removed     bool   `gorm:"index"` // 可选：记录 reorg 时 removed 日志
}
