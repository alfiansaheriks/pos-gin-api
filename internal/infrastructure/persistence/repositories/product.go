package repositories

import (
	"errors"
	"pos-gin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

var ErrProductNotFound = errors.New("product not found")

func (r *ProductRepository) Create(product *entities.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepository) FindAll() ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Preload("Category").Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uint) (*entities.Product, error) {
	var product entities.Product
	err := r.db.Preload("Category").First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) Update(product *entities.Product) error {
	return r.db.Save(product).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&entities.Product{}, id).Error
}

func (r *ProductRepository) CreateTx(tx *gorm.DB, product *entities.Product) error {
	return tx.Create(product).Error
}

func (r *ProductRepository) FindBySku(sku string) (*entities.Product, error) {
	var product entities.Product
	err := r.db.Where("sku = ?", sku).First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &product, nil
}
