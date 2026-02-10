package container

import (
	"fmt"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/config"
	"pos-gin-api/internal/domain/entities"
	messaging "pos-gin-api/internal/infrastructure/messaging"
	"pos-gin-api/internal/infrastructure/notification"
	persistenceRepo "pos-gin-api/internal/infrastructure/persistence/repositories"
	http "pos-gin-api/internal/interfaces/http"
	"pos-gin-api/internal/interfaces/http/handlers"

	"gorm.io/gorm"
)

// Container holds all dependencies following Clean Architecture
type Container struct {
	// Configuration
	cfg *config.Config
	db  *gorm.DB

	// Infrastructure Layer - Repository Implementations
	categoryRepo      *persistenceRepo.CategoryRepository
	productRepo       *persistenceRepo.ProductRepository
	inventoryRepo     *persistenceRepo.InventoryRepository
	transactionRepo   *persistenceRepo.TransactionRepository
	stockMovementRepo *persistenceRepo.StockMovementRepository

	// Application Layer - Use Cases
	categoryUseCase      *usecases.CategoryUseCase
	productUseCase       *usecases.ProductUseCase
	inventoryUseCase     *usecases.InventoryUseCase
	transactionUseCase   *usecases.TransactionUseCase
	stockMovementUseCase *usecases.StockMovementUseCase

	// Interface Layer - HTTP Handlers
	categoryHandler    *handlers.CategoryHandler
	productHandler     *handlers.ProductHandler
	inventoryHandler   *handlers.InventoryHandler
	transactionHandler *handlers.TransactionHandler

	// Infrastructure
	eventBus *messaging.RabbitMQPublisher
	telegram *notification.TelegramClient
}

func NewContainer(db *gorm.DB, cfg *config.Config) (*Container, error) {
	cc := &Container{
		cfg: cfg,
		db:  db,
	}

	// Run database migrations
	if err := cc.migrateDatabase(); err != nil {
		return nil, err
	}

	// Initialize in dependency order
	if err := cc.initRepositories(); err != nil {
		return nil, err
	}

	if err := cc.initUseCases(); err != nil {
		return nil, err
	}

	if err := cc.initHandlers(); err != nil {
		return nil, err
	}

	if err := cc.initEventBus(); err != nil {
		return nil, err
	}

	return cc, nil
}

func (cc *Container) migrateDatabase() error {
	models := []interface{}{
		&entities.Category{},
		&entities.Inventory{},
		&entities.Product{},
		&entities.StockMovement{},
		&entities.Transaction{},
		&entities.TransactionItem{},
	}

	if err := cc.db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}

func (cc *Container) initRepositories() error {
	// Initialize repository implementations
	cc.categoryRepo = persistenceRepo.NewCategoryRepository(cc.db)
	cc.productRepo = persistenceRepo.NewProductRepository(cc.db)
	cc.inventoryRepo = persistenceRepo.NewInventoryRepository(cc.db)
	cc.transactionRepo = persistenceRepo.NewTransactionRepository(cc.db)
	cc.stockMovementRepo = persistenceRepo.NewStockMovementRepository(cc.db)

	return nil
}

func (cc *Container) initUseCases() error {
	// Initialize use cases with repository dependencies
	cc.categoryUseCase = usecases.NewCategoryUseCase(cc.categoryRepo)
	cc.productUseCase = usecases.NewProductUseCase(cc.productRepo, cc.inventoryRepo)
	cc.inventoryUseCase = usecases.NewInventoryUseCase(cc.inventoryRepo)
	cc.stockMovementUseCase = usecases.NewStockMovementUseCase(cc.stockMovementRepo, cc.inventoryRepo)

	// Transaction use case will be initialized after event bus
	return nil
}

func (cc *Container) initHandlers() error {
	// Initialize HTTP handlers with use case dependencies
	cc.categoryHandler = handlers.NewCategoryHandler(cc.categoryUseCase)
	cc.productHandler = handlers.NewProductHandler(cc.productUseCase)
	cc.inventoryHandler = handlers.NewInventoryHandler(cc.inventoryUseCase)

	// Transaction handler will be initialized after use case
	return nil
}

func (cc *Container) initEventBus() error {
	setup, err := messaging.NewEventSetup(cc.cfg.RabbitMQUrl)
	if err != nil {
		return fmt.Errorf("failed to setup event bus: %w", err)
	}

	// Initialize telegram client
	cc.telegram = notification.NewTelegramClient(cc.cfg.TelegramBotToken, cc.cfg.TelegramChatID)

	// Register consumers
	if err := setup.RegisterConsumers(cc.stockMovementUseCase, cc.telegram, cc.db); err != nil {
		return fmt.Errorf("failed to register consumers: %w", err)
	}

	cc.eventBus = setup.GetPublisher()

	// Now initialize transaction use case with event bus
	cc.transactionUseCase = usecases.NewTransactionUseCase(
		cc.db,
		cc.transactionRepo,
		cc.productRepo,
		cc.eventBus,
	)

	// And transaction handler
	cc.transactionHandler = handlers.NewTransactionHandler(cc.transactionUseCase)

	return nil
}

// GetHTTPContainer returns handlers for HTTP routing
func (cc *Container) GetHTTPContainer() *http.Container {
	return &http.Container{
		CategoryHandler:    cc.categoryHandler,
		ProductsHandler:    cc.productHandler,
		InventoryHandler:   cc.inventoryHandler,
		TransactionHandler: cc.transactionHandler,
	}
}
