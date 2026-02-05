package products

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(product *Product) error {
	return r.db.Create(product).Error
}

func (r *Repository) FindById(id uint) (*Product, error) {
	var prd Product
	if err := r.db.First("id = ?", id).First(&prd).Error; err != nil {
		return nil, err
	}

	return &prd, nil
}

func (r *Repository) FindAll() ([]Product, error) {
	var prds []Product
	if err := r.db.Find(&prds).Error; err != nil {
		return nil, err
	}

	return prds, nil
}

func (r *Repository) Update(product *Product) error {
	return r.db.Save(product).Error
}
