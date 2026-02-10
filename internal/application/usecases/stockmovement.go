package usecases

import (
	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/infrastructure/persistence/repositories"

	"gorm.io/gorm"
)

type StockMovementUseCase struct {
	stockRepo     *repositories.StockMovementRepository
	inventoryRepo *repositories.InventoryRepository
}

func NewStockMovementUseCase(stockRepo *repositories.StockMovementRepository, inventoryRepo *repositories.InventoryRepository) *StockMovementUseCase {
	return &StockMovementUseCase{
		stockRepo:     stockRepo,
		inventoryRepo: inventoryRepo,
	}
}

// Out records a stock out movement and updates inventory
func (uc *StockMovementUseCase) Out(tx *gorm.DB, productID uint, qty int, invoiceNo string) error {
	// Get current inventory
	inventory, err := uc.inventoryRepo.FindByProductID(productID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create inventory with 0 stock if it doesn't exist
			inventory = &entities.Inventory{
				ProductID: productID,
				Stock:     0,
			}
		} else {
			return err
		}
	}

	// Check if sufficient stock
	if inventory.Stock < qty {
		// Allow negative stock for now, or you could return an error
		// return fmt.Errorf("insufficient stock for product %d: available %d, requested %d", productID, inventory.Stock, qty)
	}

	// Create stock movement record
	stockMovement := &entities.StockMovement{
		ProductID: productID,
		Type:      "out",
		Quantity:  qty,
		Note:      "Stock out for transaction " + invoiceNo,
	}

	if err := uc.stockRepo.CreateTx(tx, stockMovement); err != nil {
		return err
	}

	// Update inventory stock
	inventory.Stock -= qty
	if err := uc.inventoryRepo.Update(inventory); err != nil {
		return err
	}

	return nil
}

// In records a stock in movement and updates inventory
func (uc *StockMovementUseCase) In(tx *gorm.DB, productID uint, qty int, invoiceNo string) error {
	// Get current inventory
	inventory, err := uc.inventoryRepo.FindByProductID(productID)
	if err != nil {
		return err
	}

	// Create stock movement record
	stockMovement := &entities.StockMovement{
		ProductID: productID,
		Type:      "in",
		Quantity:  qty,
		Note:      "Stock in for transaction " + invoiceNo,
	}

	if err := uc.stockRepo.CreateTx(tx, stockMovement); err != nil {
		return err
	}

	// Update inventory stock
	inventory.Stock += qty
	if err := uc.inventoryRepo.Update(inventory); err != nil {
		return err
	}

	return nil
}
