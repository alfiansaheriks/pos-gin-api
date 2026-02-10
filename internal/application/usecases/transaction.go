package usecases

import (
	"fmt"
	"time"

	"pos-gin-api/internal/domain/entities"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/infrastructure/persistence/repositories"
	"pos-gin-api/internal/interfaces/http/dto"

	"gorm.io/gorm"
)

// EventPublisher interface to avoid import cycle
type EventPublisher interface {
	Publish(eventName string, data interface{}) error
}

type TransactionUseCase struct {
	db              *gorm.DB
	transactionRepo *repositories.TransactionRepository
	productRepo     *repositories.ProductRepository
	eventBus        EventPublisher
}

func NewTransactionUseCase(
	db *gorm.DB,
	transactionRepo *repositories.TransactionRepository,
	productRepo *repositories.ProductRepository,
	eventBus EventPublisher,
) *TransactionUseCase {
	return &TransactionUseCase{
		db:              db,
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
		eventBus:        eventBus,
	}
}

type CreateTransactionRequest struct {
	Items []TransactionItemRequest `json:"items"`
}

type TransactionItemRequest struct {
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`
}

func (uc *TransactionUseCase) CreateTransaction(req dto.CreateTransactionRequest) (*entities.Transaction, error) {
	// Generate invoice number
	invoiceNo := fmt.Sprintf("INV-%d", time.Now().Unix())

	// Calculate total
	var total float64
	var transactionItems []entities.TransactionItem

	for _, item := range req.Items {
		product, err := uc.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}

		itemTotal := float64(product.Price) * float64(item.Qty)
		total += itemTotal

		transactionItems = append(transactionItems, entities.TransactionItem{
			ProductID: item.ProductID,
			Qty:       item.Qty,
			Price:     product.Price,
			Subtotal:  int64(itemTotal),
		})
	}

	// Create transaction
	transaction := &entities.Transaction{
		InvoiceNo:   invoiceNo,
		TotalAmount: int64(total),
	}

	// Use database transaction to ensure consistency
	err := uc.db.Transaction(func(tx *gorm.DB) error {
		// Create transaction
		if err := uc.transactionRepo.CreateTx(tx, transaction); err != nil {
			return err
		}

		// Update transaction items with the transaction ID
		for i := range transactionItems {
			transactionItems[i].TransactionID = transaction.ID
		}

		// Create transaction items
		if err := uc.transactionRepo.CreateItemsTx(tx, transactionItems); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Publish event
	eventItems := make([]event.Item, 0, len(req.Items))
	for _, item := range req.Items {
		product, err := uc.productRepo.FindByID(item.ProductID)
		if err != nil {
			continue
		}
		eventItems = append(eventItems, event.Item{
			ProductID:   item.ProductID,
			ProductName: product.Name,
			Qty:         item.Qty,
			Price:       float64(product.Price),
		})
	}

	evt := event.TransactionCreatedEvent{
		TransactionID: transaction.ID,
		InvoiceNo:     invoiceNo,
		Items:         eventItems,
	}

	// Publish event with proper routing key
	if err := uc.eventBus.Publish(event.TransactionCreatedEventName, evt); err != nil {
		return nil, fmt.Errorf("failed to publish event: %w", err)
	}

	return transaction, nil
}
