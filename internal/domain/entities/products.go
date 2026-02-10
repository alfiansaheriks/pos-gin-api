package entities

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CategoryID  uint           `json:"category_id"`
	Category    *Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Name        string         `gorm:"size:100;not null" json:"name"`
	Sku         string         `gorm:"size:50;uniqueIndex;not null" json:"sku"`
	Description string         `gorm:"type:text" json:"description"`
	Price       int64          `gorm:"type:decimal(10,2)" json:"price"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
