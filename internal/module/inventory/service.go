package inventory

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateInventoryRequest) (*Inventory, error) {
	_, err := s.repo.FindByProductID(req.ProductID)

	if err == nil {
		return nil, errors.New("inventory already exists")
	}

	inv := &Inventory{
		ProductID: req.ProductID,
		Stock:     req.Stock,
	}

	if err := s.repo.Create(inv); err != nil {
		return nil, err
	}

	return inv, nil
}

func (s *Service) UpdateStock(productID uint, req UpdateStockRequest) (*Inventory, error) {
	inv, err := s.repo.FindByProductID(productID)
	if err != nil {
		return nil, errors.New("Inventory not found")
	}

	inv.Stock = req.Stock

	if err := s.repo.Update(inv); err != nil {
		return nil, err
	}

	return inv, nil
}
