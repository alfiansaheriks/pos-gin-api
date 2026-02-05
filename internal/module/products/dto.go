package products

func ToProductResponse(product *Product) ProductResponse {
	return ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
	}
}

func ToProductsResponse(products []Product) []ProductResponse {
	responses := make([]ProductResponse, len(products))
	for i, prd := range products {
		responses[i] = ToProductResponse(&prd)
	}
	return responses
}
