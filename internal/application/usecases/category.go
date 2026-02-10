package usecases

import (
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/infrastructure/persistence/repositories"
	"pos-gin-api/internal/interfaces/http/dto"
)

type CategoryUseCase struct {
	categoryRepo *repositories.CategoryRepository
}

func NewCategoryUseCase(categoryRepo *repositories.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{
		categoryRepo: categoryRepo,
	}
}

func (uc *CategoryUseCase) CreateCategory(req *dto.CreateCategoryRequest) (*entities.Category, error) {
	category := &entities.Category{
		Name:     req.Name,
		IsActive: true,
	}

	if err := uc.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (uc *CategoryUseCase) GetAllCategories() ([]*entities.Category, error) {
	categories, err := uc.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Convert to slice of pointers
	result := make([]*entities.Category, len(categories))
	for i := range categories {
		result[i] = &categories[i]
	}

	return result, nil
}

func (uc *CategoryUseCase) GetCategoryByID(id uint) (*entities.Category, error) {
	return uc.categoryRepo.FindById(id)
}

func (uc *CategoryUseCase) UpdateCategory(id uint, req *dto.UpdateCategoryRequest) (*entities.Category, error) {
	category, err := uc.categoryRepo.FindById(id)
	if err != nil {
		return nil, err
	}

	category.Name = req.Name
	category.IsActive = req.IsActive

	if err := uc.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	return category, nil
}
