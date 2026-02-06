package inventory

import (
	"pos-gin-api/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(inventory *models.Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *Repository) FindByProductID(productID uint) (*models.Inventory, error) {
	var inv models.Inventory
	if err := r.db.Where("product_id = ?", productID).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *Repository) Update(inventory *models.Inventory) error {
	return r.db.Save(inventory).Error
}

func (r *Repository) CreateTx(tx *gorm.DB, inventory *models.Inventory) error {
	return tx.Create(inventory).Error
}
