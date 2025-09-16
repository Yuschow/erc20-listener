package service

import (
	"context"
	"erc20-listener/models"

	"gorm.io/gorm"
)

type UserAddressService interface {
	Create(ctx context.Context, address *models.UserAddress) error
	List(ctx context.Context, userID uint64) ([]models.UserAddress, error)
}

type UserBalanceService interface {
	Get(ctx context.Context, userID uint64, tokenID uint64) (*models.UserBalance, error)
	ListPage(ctx context.Context, userID uint64, page, size int) ([]models.UserBalance, int64, error)
}

type BalanceChangeService interface {
	Get(ctx context.Context, userID uint64, tokenID uint64) ([]models.BalanceChange, error)
	ListPage(ctx context.Context, userID uint64, page, size int) ([]models.BalanceChange, int64, error)
}

type userAddressService struct {
	db *gorm.DB
}

type userBalanceService struct {
	db *gorm.DB
}

type balanceChangeService struct {
	db *gorm.DB
}

func NewUserAddressService(db *gorm.DB) UserAddressService {
	return &userAddressService{db: db}
}

func NewUserBalanceService(db *gorm.DB) UserBalanceService {
	return &userBalanceService{db: db}
}

func NewBalanceChangeService(db *gorm.DB) BalanceChangeService {
	return &balanceChangeService{db: db}
}

func (s *userAddressService) Create(ctx context.Context, address *models.UserAddress) error {
	return s.db.WithContext(ctx).Create(address).Error
}

func (s *userAddressService) List(ctx context.Context, userID uint64) ([]models.UserAddress, error) {
	var list []models.UserAddress
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *userBalanceService) Get(ctx context.Context, userID uint64, tokenID uint64) (*models.UserBalance, error) {
	var bal models.UserBalance
	if err := s.db.WithContext(ctx).Where("user_id = ? AND token_id = ?", userID, tokenID).First(&bal).Error; err != nil {
		return nil, err
	}
	return &bal, nil
}

func (s *userBalanceService) ListPage(ctx context.Context, userID uint64, page, size int) ([]models.UserBalance, int64, error) {
	var list []models.UserBalance
	var total int64
	query := s.db.WithContext(ctx).Model(&models.UserBalance{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *balanceChangeService) Get(ctx context.Context, userID uint64, tokenID uint64) ([]models.BalanceChange, error) {
	var change []models.BalanceChange
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND token_id = ?", userID, tokenID).Find(&change).Error; err != nil {
		return nil, err
	}
	return change, nil
}

func (s *balanceChangeService) ListPage(ctx context.Context, userID uint64, page, size int) ([]models.BalanceChange, int64, error) {
	var list []models.BalanceChange
	var total int64
	query := s.db.WithContext(ctx).Model(&models.BalanceChange{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
