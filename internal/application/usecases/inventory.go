package usecases

import (
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/infrastructure/persistence/repositories"
)

type InventoryUseCase struct {
	inventoryRepo *repositories.InventoryRepository
}

func NewInventoryUseCase(inventoryRepo *repositories.InventoryRepository) *InventoryUseCase {
	return &InventoryUseCase{
		inventoryRepo: inventoryRepo,
	}
}

func (uc *InventoryUseCase) GetByProductID(productID uint) (*entities.Inventory, error) {
	return uc.inventoryRepo.FindByProductID(productID)
}

func (uc *InventoryUseCase) CreateInventory(productID uint, initialStock int) (*entities.Inventory, error) {
	inventory := &entities.Inventory{
		ProductID: productID,
		Stock:     initialStock,
	}

	if err := uc.inventoryRepo.Create(inventory); err != nil {
		return nil, err
	}

	return inventory, nil
}

func (uc *InventoryUseCase) UpdateStock(productID uint, newStock int) (*entities.Inventory, error) {
	inventory, err := uc.inventoryRepo.FindByProductID(productID)
	if err != nil {
		return nil, err
	}

	inventory.Stock = newStock

	if err := uc.inventoryRepo.Update(inventory); err != nil {
		return nil, err
	}

	return inventory, nil
}
