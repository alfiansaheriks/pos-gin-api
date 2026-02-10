package repositories

import (
	"errors"
	"pos-gin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

var ErrCategoryNotFound = errors.New("category not found")

func (r *CategoryRepository) Create(category *entities.Category) error {
	return r.db.Create(category).Error
}

func (r *CategoryRepository) FindAll() ([]entities.Category, error) {
	var categories []entities.Category
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *CategoryRepository) FindById(ID uint) (*entities.Category, error) {
	var category entities.Category
	err := r.db.First(&category, ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}

		return nil, err
	}

	return &category, nil
}

func (r *CategoryRepository) Update(category *entities.Category) error {
	return r.db.Save(category).Error
}
