package category

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateCategoryRequest) (*Category, error) {
	if req.Name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	category := &Category{
		Name:     req.Name,
		IsActive: true,
	}

	if err := s.repo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *Service) GetAll() ([]Category, error) {
	return s.repo.FindAll()
}

func (s *Service) Update(id uint, req UpdateCategoryRequest) (*Category, error) {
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
