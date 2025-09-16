package models

import "gorm.io/gorm"

type Token struct {
	gorm.Model
	ChainID  uint64 `gorm:"index;not null;uniqueIndex:uniq_chain_token"`         // EIP-155
	Address  string `gorm:"size:42;not null;index;uniqueIndex:uniq_chain_token"` // 0x + 40, 存小写
	Symbol   string `gorm:"size:32"`
	Decimals int    `gorm:"default:18"`
}
