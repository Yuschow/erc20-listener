package service

import (
	"context"
	"erc20-listener/models"

	"gorm.io/gorm"
)

type ContractService interface {
	List(ctx context.Context) ([]models.Contract, error)
	Create(ctx context.Context, c *models.Contract) error
}

type contractService struct {
	db *gorm.DB
}

func NewContractService(db *gorm.DB) ContractService {
	return &contractService{db: db}
}

func (s *contractService) List(ctx context.Context) ([]models.Contract, error) {
	var list []models.Contract
	if err := s.db.WithContext(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *contractService) Create(ctx context.Context, c *models.Contract) error {
	return s.db.WithContext(ctx).Create(c).Error
}
