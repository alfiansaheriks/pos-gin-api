package stockmovement

import (
	"errors"
	"pos-gin-api/internal/models"
	"pos-gin-api/internal/module/inventory"

	"gorm.io/gorm"
)

type Service struct {
	repo          *Repository
	inventoryRepo *inventory.Repository
	db            *gorm.DB
}

func NewService(repo *Repository, inventoryRepo *inventory.Repository, db *gorm.DB) *Service {
	return &Service{
		repo:          repo,
		inventoryRepo: inventoryRepo,
		db:            db,
	}
}

func (s *Service) Create(req CreateStockMovementRequest) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		inv, err := s.inventoryRepo.FindByProductID(req.ProductID)
		if err != nil {
			return errors.New("inventory not found")
		}

		switch req.Type {
		case "IN":
			inv.Stock += req.Quantity
		case "OUT":
			if inv.Stock < req.Quantity {
				return errors.New("insufficent stock")
			}
			inv.Stock -= req.Quantity
		case "ADJUST":
			inv.Stock = req.Quantity
		}

		if err := tx.Save(inv).Error; err != nil {
			return err
		}

		movement := &models.StockMovement{
			ProductID: req.ProductID,
			Type:      req.Type,
			Quantity:  req.Quantity,
			Note:      req.Note,
		}

		return s.repo.CreateTx(tx, movement)

	})
}
