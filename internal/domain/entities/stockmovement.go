package entities

import "time"

type StockMovement struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID uint   `gorm:"index;not null" json:"product_id"`
	Type      string `gorm:"type:varchar(50);not null" json:"type"`
	Quantity  int    `gorm:"not null" json:"quantity"`
	Note      string
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}
