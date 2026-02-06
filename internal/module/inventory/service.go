package inventory

import (
	"errors"
	"pos-gin-api/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	repo *Repository
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) Create(req CreateInventoryRequest) (*models.Inventory, error) {
	_, err := s.repo.FindByProductID(req.ProductID)

	if err == nil {
		return nil, errors.New("inventory already exists")
	}

	inv := &models.Inventory{
		ProductID: req.ProductID,
		Stock:     req.Stock,
	}

	if err := s.repo.Create(inv); err != nil {
		return nil, err
	}

	return inv, nil
}

func (s *Service) UpdateStock(productID uint, req UpdateStockRequest) (*models.Inventory, error) {
	inv, err := s.repo.FindByProductID(productID)
	if err != nil {
		return nil, errors.New("Inventory not found")
	}

	inv.Stock = req.Stock

	if err := s.repo.Update(inv); err != nil {
		return nil, err
	}

	return inv, nil
}

func (s *Service) FindByProductID(productID uint) (*models.Inventory, error) {
	return s.repo.FindByProductID(productID)
}

func (s *Service) CreateWithTx(tx *gorm.DB, req CreateInventoryRequest) error {
	inv := &models.Inventory{
		ProductID: req.ProductID,
		Stock:     req.Stock,
	}
	return s.repo.CreateTx(tx, inv)
}

func (s *Service) DB() *gorm.DB {
	return s.db
}
