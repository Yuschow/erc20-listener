package models

import "gorm.io/gorm"

// 用户地址（同一用户、同一链、同一地址唯一）
type UserAddress struct {
	gorm.Model
	UserID  uint   `gorm:"not null;index;uniqueIndex:uniq_user_addr"`
	ChainID uint64 `gorm:"not null;index;uniqueIndex:uniq_user_addr"`
	Address string `gorm:"size:42;not null;index;uniqueIndex:uniq_user_addr"` // 存小写
}

// 用户余额聚合（同一用户、同一 Token 唯一）
type UserBalance struct {
	gorm.Model
	ChainID uint64 `gorm:"not null;index;uniqueIndex:uniq_user_token"`
	UserID  uint   `gorm:"not null;index;uniqueIndex:uniq_user_token"`
	TokenID uint   `gorm:"not null;index;uniqueIndex:uniq_user_token"`
	Balance string `gorm:"size:78;not null;default:0"`
}

// 余额变动明细（去重，便于对账与回滚）
type BalanceChange struct {
	gorm.Model
	ChainID     uint64 `gorm:"not null;index;uniqueIndex:uniq_change_src"`
	UserID      uint   `gorm:"not null;index;uniqueIndex:uniq_change_src"`
	TokenID     uint   `gorm:"not null;index;uniqueIndex:uniq_change_src"`
	Delta       string `gorm:"size:78;not null"` // 正负都用字符串
	BlockNumber uint64 `gorm:"index"`
	TxHash      string `gorm:"size:66;not null;index;uniqueIndex:uniq_change_src"`
	LogIndex    uint   `gorm:"not null;index;uniqueIndex:uniq_change_src"`
	Reason      string `gorm:"size:32"` // transfer_in/out 等
}
