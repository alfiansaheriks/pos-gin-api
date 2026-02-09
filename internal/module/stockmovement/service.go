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

func NewService(
	repo *Repository,
	inventoryRepo *inventory.Repository,
	db *gorm.DB,
) *Service {
	return &Service{
		repo:          repo,
		inventoryRepo: inventoryRepo,
		db:            db,
	}
}

func (s *Service) In(
	tx *gorm.DB,
	productID uint,
	qty int,
	note string,
) error {
	return s.move(tx, productID, "IN", qty, note)
}

func (s *Service) Out(
	tx *gorm.DB,
	productID uint,
	qty int,
	note string,
) error {
	return s.move(tx, productID, "OUT", qty, note)
}

func (s *Service) Adjust(
	tx *gorm.DB,
	productID uint,
	qty int,
	note string,
) error {
	return s.move(tx, productID, "ADJUST", qty, note)
}

func (s *Service) move(
	tx *gorm.DB,
	productID uint,
	mType string,
	qty int,
	note string,
) error {
	var inv models.Inventory

	if err := tx.
		Where("product_id = ?", productID).
		First(&inv).Error; err != nil {
		return errors.New("inventory not found")
	}

	switch mType {
	case "IN":
		inv.Stock += qty

	case "OUT":
		if inv.Stock < qty {
			return errors.New("insufficient stock")
		}
		inv.Stock -= qty

	case "ADJUST":
		inv.Stock = qty
	}

	if err := tx.Save(&inv).Error; err != nil {
		return err
	}

	movement := &models.StockMovement{
		ProductID: productID,
		Type:      mType,
		Quantity:  qty,
		Note:      note,
	}

	return s.repo.CreateTx(tx, movement)
}
