package products

import (
	"errors"
	"pos-gin-api/internal/models"
	"pos-gin-api/internal/module/inventory"
	"pos-gin-api/internal/module/stockmovement"

	"gorm.io/gorm"
)

type Service struct {
	repo                 *Repository
	inventoryService     *inventory.Service
	stockMovementService *stockmovement.Service
}

func NewService(repo *Repository, inventoryService *inventory.Service, stockMovementService *stockmovement.Service) *Service {
	return &Service{
		repo:                 repo,
		inventoryService:     inventoryService,
		stockMovementService: stockMovementService,
	}
}

func (s *Service) Create(req CreateProductRequest) (*models.Product, error) {
	_, err := s.repo.FindBySku(req.Sku)
	if err == nil {
		return nil, errors.New("Sku already exists")
	}

	var product *models.Product

	err = s.inventoryService.DB().Transaction(func(tx *gorm.DB) error {
		p := &models.Product{
			Name:        req.Name,
			Sku:         req.Sku,
			Description: req.Description,
			Price:       req.Price,
			CategoryID:  req.CategoryID,
		}

		if err := s.repo.CreateTx(tx, p); err != nil {
			return err
		}

		if err := s.inventoryService.CreateWithTx(tx, inventory.CreateInventoryRequest{
			ProductID: p.ID,
			Stock:     0,
		}); err != nil {
			return err
		}

		if s.stockMovementService == nil {
			return errors.New("stock movement service is not initialized")
		}

		if err := s.stockMovementService.CreateWithTx(tx, stockmovement.CreateStockMovementRequest{
			ProductID: p.ID,
			Type:      "IN",
			Quantity:  req.InitialStock,
			Note:      "Initial stock on product creation",
		}); err != nil {
			return err
		}

		product = p
		return nil
	})

	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *Service) GetAll() ([]models.Product, error) {
	return s.repo.FindAll()
}

func (s *Service) GetByID(id uint) (*models.Product, error) {
	return s.repo.FindByID(id)
}

func (s *Service) Update(id uint, req UpdateProductRequest) (*models.Product, error) {
	if req.Name == "" {
		return nil, errors.New("product name cannot be empty")
	}

	if req.Price <= 0 {
		return nil, errors.New("product price must be greater than 0")
	}

	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	product.CategoryID = req.CategoryID
	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *Service) Delete(id uint) error {
	return s.repo.Delete(id)
}
