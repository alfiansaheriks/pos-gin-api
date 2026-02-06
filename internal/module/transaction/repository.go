package transaction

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

func (r *Repository) CreateTx(tx *gorm.DB, transaction *models.Transaction) error {
	return tx.Create(transaction).Error
}

func (r *Repository) CreateItemsTx(tx *gorm.DB, items []models.TransactionItem) error {
	return tx.Create(&items).Error
}
