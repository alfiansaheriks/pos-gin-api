package inventory

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(inventory *Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *Repository) FindByProductID(productID uint) (*Inventory, error) {
	var inv Inventory
	if err := r.db.Where("product_id = ?", productID).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *Repository) Update(inventory *Inventory) error {
	return r.db.Save(inventory).Error
}
