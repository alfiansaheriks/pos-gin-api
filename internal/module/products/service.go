package products

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req ProductRequest) (*Product, error) {
	prd := &Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	if err := s.repo.Create(prd); err != nil {
		return nil, err
	}

	return prd, nil
}

func (s *Service) GetById(id uint) (*Product, error) {
	return s.repo.FindById(id)
}

func (s *Service) GetAll() ([]Product, error) {
	return s.repo.FindAll()
}

func (s *Service) Update(id uint, req ProductRequest) (*Product, error) {
	if req.Name == "" {
		return nil, errors.New("product name cannot be empty")
	}

	prd, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	prd.Name = req.Name
	prd.Description = req.Description
	prd.Price = req.Price

	if err := s.repo.Update(prd); err != nil {
		return nil, err
	}

	return prd, nil
}
