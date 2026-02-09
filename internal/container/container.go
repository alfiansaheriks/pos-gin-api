package container

import (
	"fmt"
	"log"

	"pos-gin-api/internal/config"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/models"
	"pos-gin-api/internal/module/category"
	"pos-gin-api/internal/module/inventory"
	"pos-gin-api/internal/module/products"
	"pos-gin-api/internal/module/stockmovement"
	"pos-gin-api/internal/module/transaction"
	"pos-gin-api/internal/router"

	eventinfra "pos-gin-api/internal/infra/event"

	amqp "github.com/rabbitmq/amqp091-go"

	"gorm.io/gorm"
)

// ServiceContainer holds all application dependencies
type ServiceContainer struct {
	db                      *gorm.DB
	cfg                     *config.Config
	categoryRepository      *category.Repository
	categoryService         *category.Service
	categoryHandler         *category.Handler
	inventoryRepository     *inventory.Repository
	inventoryService        *inventory.Service
	inventoryHandler        *inventory.Handler
	productsRepository      *products.Repository
	productsService         *products.Service
	productsHandler         *products.Handler
	stockMovementRepository *stockmovement.Repository
	stockMovementService    *stockmovement.Service
	transactionRepository   *transaction.Repository
	transactionService      *transaction.Service
	transactionHandler      *transaction.Handler
	eventBus                event.EventBus
	rabbitChannel           *amqp.Channel
	stockMovementConsumer   *eventinfra.StockMovementConsumer
}

func New(db *gorm.DB, cfg *config.Config) (*ServiceContainer, error) {
	sc := &ServiceContainer{
		db:  db,
		cfg: cfg,
	}

	if err := db.AutoMigrate(&models.Category{}, &models.Inventory{}, &models.Product{}, &models.StockMovement{}, &models.Transaction{}, &models.TransactionItem{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := sc.initModules(); err != nil {
		return nil, err
	}

	return sc, nil
}

func (sc *ServiceContainer) initModules() error {
	if err := sc.initCategoryModule(); err != nil {
		return err
	}
	if err := sc.initInventoryModule(); err != nil {
		return err
	}
	if err := sc.initStockMovementModule(); err != nil {
		return err
	}
	if err := sc.initEventBus(); err != nil {
		return err
	}
	if err := sc.initProductsModule(); err != nil {
		return err
	}
	if err := sc.initTransactionRepository(); err != nil {
		return err
	}
	return nil
}

func (sc *ServiceContainer) initEventBus() error {
	conn, err := amqp.Dial(sc.cfg.RabbitMQUrl)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		return err
	}

	_, err = ch.QueueDeclare(
		event.TransactionCreatedEventName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	sc.eventBus = eventinfra.NewRabbitMQPublisher(ch)

	sc.rabbitChannel = ch

	// Create stock movement consumer
	sc.stockMovementConsumer = eventinfra.NewStockMovementConsumer(sc.stockMovementService, sc.db)

	// Start consumer in a goroutine
	consumer := eventinfra.NewRabbitMQConsumer(ch)
	go func() {
		if err := consumer.Consume(event.TransactionCreatedEventName, sc.stockMovementConsumer.Handle); err != nil {
			log.Printf("Failed to start consumer: %v", err)
		}
	}()

	return nil
}

func (sc *ServiceContainer) initCategoryModule() error {
	sc.categoryRepository = category.NewRepository(sc.db)
	sc.categoryService = category.NewService(sc.categoryRepository)
	sc.categoryHandler = category.NewHandler(sc.categoryService)
	return nil
}

func (sc *ServiceContainer) initProductsModule() error {
	sc.productsRepository = products.NewRepository(sc.db)
	sc.productsService = products.NewService(sc.productsRepository, sc.inventoryService, sc.stockMovementService)
	sc.productsHandler = products.NewHandler(sc.productsService)
	return nil
}

func (sc *ServiceContainer) initInventoryModule() error {
	sc.inventoryRepository = inventory.NewRepository(sc.db)
	sc.inventoryService = inventory.NewService(sc.inventoryRepository, sc.db)
	sc.inventoryHandler = inventory.NewHandler(sc.inventoryService)
	return nil
}

func (sc *ServiceContainer) initStockMovementModule() error {
	sc.stockMovementRepository = stockmovement.NewRepository(sc.db)
	sc.stockMovementService = stockmovement.NewService(sc.stockMovementRepository, sc.inventoryRepository, sc.db)
	return nil
}

func (sc *ServiceContainer) initTransactionRepository() error {
	sc.transactionRepository = transaction.NewRepository(sc.db)
	sc.transactionService = transaction.NewService(sc.transactionRepository, sc.db, sc.productsRepository, sc.eventBus)
	sc.transactionHandler = transaction.NewHandler(sc.transactionService)
	return nil
}

func (sc *ServiceContainer) GetRouterContainer() *router.Container {
	return &router.Container{
		CategoryHandler:    sc.categoryHandler,
		ProductsHandler:    sc.productsHandler,
		InventoryHandler:   sc.inventoryHandler,
		TransactionHandler: sc.transactionHandler,
	}
}
