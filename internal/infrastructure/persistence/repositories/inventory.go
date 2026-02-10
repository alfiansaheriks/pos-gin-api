package repositories

import (
	"pos-gin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) Create(inventory *entities.Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *InventoryRepository) FindByProductID(productID uint) (*entities.Inventory, error) {
	var inv entities.Inventory
	if err := r.db.Where("product_id = ?", productID).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *InventoryRepository) Update(inventory *entities.Inventory) error {
	return r.db.Save(inventory).Error
}

func (r *InventoryRepository) CreateTx(tx *gorm.DB, inventory *entities.Inventory) error {
	return tx.Create(inventory).Error
}
