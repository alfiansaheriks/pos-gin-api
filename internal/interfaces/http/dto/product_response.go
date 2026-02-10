package dto

import "pos-gin-api/internal/domain/entities"

type ProductResponse struct {
	ID           uint   `json:"id"`
	CategoryID   uint   `json:"category_id"`
	CategoryName string `json:"category_name"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Price        int64  `json:"price"`
}

func ToProductResponse(product *entities.Product) *ProductResponse {
	categoryName := ""
	if product.Category != nil {
		categoryName = product.Category.Name
	}

	return &ProductResponse{
		ID:           product.ID,
		CategoryID:   product.CategoryID,
		CategoryName: categoryName,
		Name:         product.Name,
		Description:  product.Description,
		Price:        product.Price,
	}
}

func ToProductResponses(products []entities.Product) []ProductResponse {
	responses := make([]ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *ToProductResponse(&product)
	}
	return responses
}
