package repositories

import "pos-gin-api/internal/domain/entities"

// CategoryRepository defines the interface for category data access
type CategoryRepository interface {
	FindByID(id uint) (*entities.Category, error)
	FindAll() ([]*entities.Category, error)
	Create(category *entities.Category) error
	Update(category *entities.Category) error
	Delete(id uint) error
}

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	FindByID(id uint) (*entities.Product, error)
	FindAll() ([]*entities.Product, error)
	Create(product *entities.Product) error
	Update(product *entities.Product) error
	Delete(id uint) error
	FindByCategoryID(categoryID uint) ([]*entities.Product, error)
}

// InventoryRepository defines the interface for inventory data access
type InventoryRepository interface {
	FindByProductID(productID uint) (*entities.Inventory, error)
	Create(inventory *entities.Inventory) error
	Update(inventory *entities.Inventory) error
	UpdateStock(productID uint, quantity int) error
}

// TransactionRepository defines the interface for transaction data access
type TransactionRepository interface {
	FindByID(id uint) (*entities.Transaction, error)
	FindAll() ([]*entities.Transaction, error)
	Create(transaction *entities.Transaction) error
	CreateWithItems(transaction *entities.Transaction, items []entities.TransactionItem) error
}

// StockMovementRepository defines the interface for stock movement data access
type StockMovementRepository interface {
	FindByProductID(productID uint) ([]*entities.StockMovement, error)
	Create(stockMovement *entities.StockMovement) error
	FindAll() ([]*entities.StockMovement, error)
}
