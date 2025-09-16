package models

import "gorm.io/gorm"

type Contract struct {
	gorm.Model
	ChainID    uint64 `gorm:"index:idx_chain_addr,unique;not null"`
	Address    string `gorm:"index:idx_chain_addr,unique;size:42;not null"` // 0x...
	Name       string `gorm:"size:64"`
	Type       string `gorm:"size:32"` // token/bridge/other
	StartBlock uint64 `gorm:"default:0"`
	Enabled    bool   `gorm:"default:true;index"`
}
