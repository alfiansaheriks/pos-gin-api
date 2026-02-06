package stockmovement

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

func (r *Repository) CreateTx(tx *gorm.DB, m *models.StockMovement) error {
	return tx.Create(m).Error
}
