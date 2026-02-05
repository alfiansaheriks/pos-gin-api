package category

import (
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

var ErrCategoryNotFound = errors.New("category not found")

func (r *Repository) Create(category *Category) error {
	return r.db.Create(category).Error
}

func (r *Repository) FindAll() ([]Category, error) {
	var categories []Category
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *Repository) FindById(ID uint) (*Category, error) {
	var category Category
	err := r.db.First(&category, ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}

		return nil, err
	}

	return &category, nil
}

func (r *Repository) Update(category *Category) error {
	return r.db.Save(category).Error
}
