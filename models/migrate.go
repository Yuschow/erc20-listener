package models

import "gorm.io/gorm"

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&TransferEvent{},
		&Chain{},
		&UserAddress{},
		&UserBalance{},
		&BalanceChange{},
		&Contract{},
		&UserPoints{},
		&PointsAccrual{},
		&BalanceProjectionCursor{},
	)
}
