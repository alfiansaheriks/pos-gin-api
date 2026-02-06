package products

import "pos-gin-api/internal/models"

type ProductResponse struct {
	ID           uint    `json:"id"`
	CategoryID   uint    `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
}

func ToProductResponse(product *models.Product) *ProductResponse {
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

func ToProductResponses(products []models.Product) []ProductResponse {
	responses := make([]ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *ToProductResponse(&product)
	}
	return responses
}
