package models

import (
	"time"

	"gorm.io/gorm"
)

type UserPoints struct {
	gorm.Model
	ChainID uint64 `gorm:"not null;index;uniqueIndex:ux_user_points"`
	UserID  uint   `gorm:"not null;uniqueIndex:ux_user_points"`
	Total   string `gorm:"size:78;not null;default:0"` // 十进制字符串
}

type PointsAccrual struct {
	gorm.Model
	ChainID   uint64    `gorm:"not null;index;uniqueIndex:uniq_user_hour"`
	UserID    uint      `gorm:"index:uniq_user_hour,unique;not null"`
	HourStart time.Time `gorm:"index:uniq_user_hour,unique;not null"` // UTC 整点
	Amount    string    `gorm:"size:78;not null"`                     // 十进制字符串（按固定小数位）
	Rate      string    `gorm:"size:32;not null"`                     // 记录本次使用的利率，如 "0.05"
	Decimals  uint      `gorm:"not null;default:18"`                  // 小数位

}

type BalanceProjectionCursor struct {
	gorm.Model
	ChainID   uint64 `gorm:"uniqueIndex;not null"`
	LastBlock uint64 `gorm:"not null;default:0"`
}
