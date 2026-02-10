package usecases

import (
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/infrastructure/persistence/repositories"
	"pos-gin-api/internal/interfaces/http/dto"
)

type ProductUseCase struct {
	productRepo   *repositories.ProductRepository
	inventoryRepo *repositories.InventoryRepository
}

func NewProductUseCase(productRepo *repositories.ProductRepository, inventoryRepo *repositories.InventoryRepository) *ProductUseCase {
	return &ProductUseCase{
		productRepo:   productRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (uc *ProductUseCase) CreateProduct(req *dto.CreateProductRequest) (*entities.Product, error) {
	product := &entities.Product{
		Name:        req.Name,
		Sku:         req.Sku,
		Price:       req.Price,
		CategoryID:  req.CategoryID,
		Description: req.Description,
	}

	if err := uc.productRepo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (uc *ProductUseCase) GetAllProducts() ([]*entities.Product, error) {
	products, err := uc.productRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Convert to slice of pointers
	result := make([]*entities.Product, len(products))
	for i := range products {
		result[i] = &products[i]
	}

	return result, nil
}

func (uc *ProductUseCase) GetProductByID(id uint) (*entities.Product, error) {
	return uc.productRepo.FindByID(id)
}

func (uc *ProductUseCase) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*entities.Product, error) {
	product, err := uc.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	product.Name = req.Name
	product.Price = req.Price
	product.CategoryID = req.CategoryID
	product.Description = req.Description

	if err := uc.productRepo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (uc *ProductUseCase) DeleteProduct(id uint) error {
	return uc.productRepo.Delete(id)
}
