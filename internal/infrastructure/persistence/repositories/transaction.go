package repositories

import (
	"pos-gin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) CreateTx(tx *gorm.DB, transaction *entities.Transaction) error {
	return tx.Create(transaction).Error
}

func (r *TransactionRepository) CreateItemsTx(tx *gorm.DB, items []entities.TransactionItem) error {
	return tx.Create(&items).Error
}
