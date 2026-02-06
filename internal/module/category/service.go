package category

import (
	"errors"
	"pos-gin-api/internal/models"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateCategoryRequest) (*models.Category, error) {
	if req.Name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	category := &models.Category{
		Name:     req.Name,
		IsActive: true,
	}

	if err := s.repo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *Service) GetAll() ([]models.Category, error) {
	return s.repo.FindAll()
}

func (s *Service) Update(id uint, req UpdateCategoryRequest) (*models.Category, error) {
	if req.Name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	category, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	category.Name = req.Name
	category.IsActive = req.IsActive

	if err := s.repo.Update(category); err != nil {
		return nil, err
	}

	return category, nil
}
