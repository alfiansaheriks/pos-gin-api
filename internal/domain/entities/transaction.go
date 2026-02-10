package entities

import (
	"time"
)

type Transaction struct {
	ID          uint   `gorm:"primaryKey;autoIncrement"`
	InvoiceNo   string `gorm:"uniqueIndex;not null"`
	TotalAmount int64  `gorm:"not null"`
	CreatedAt   time.Time
}

type TransactionItem struct {
	ID            uint  `gorm:"primaryKey;autoIncrement"`
	TransactionID uint  `gorm:"index;not null"`
	ProductID     uint  `gorm:"not null"`
	Qty           int   `gorm:"not null"`
	Price         int64 `gorm:"not null"`
	Subtotal      int64 `gorm:"not null"`
}
