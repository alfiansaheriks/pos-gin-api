package category

func ToCategoryResponse(category *Category) CategoryResponse {
	return CategoryResponse{
		ID:       category.ID,
		Name:     category.Name,
		IsActive: category.IsActive,
	}
}

func ToCategoryResponses(categories []Category) []CategoryResponse {
	res := make([]CategoryResponse, 0, len(categories))
	for _, c := range categories {
		res = append(res, ToCategoryResponse(&c))
	}
	return res
}
