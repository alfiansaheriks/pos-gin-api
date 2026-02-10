package repositories

import (
	"pos-gin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type StockMovementRepository struct {
	db *gorm.DB
}

func NewStockMovementRepository(db *gorm.DB) *StockMovementRepository {
	return &StockMovementRepository{db: db}
}

func (r *StockMovementRepository) CreateTx(tx *gorm.DB, m *entities.StockMovement) error {
	return tx.Create(m).Error
}
