package handlers

import (
	"encoding/json"
	"errors"
	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/domain/event"

	"gorm.io/gorm"
)

// StockMovementConsumer handles transaction.created events
// to update stock movements in the system
type StockMovementConsumer struct {
	stockUseCase *usecases.StockMovementUseCase
	db           *gorm.DB
}

func NewStockMovementConsumer(
	stockUseCase *usecases.StockMovementUseCase,
	db *gorm.DB,
) *StockMovementConsumer {
	return &StockMovementConsumer{
		stockUseCase: stockUseCase,
		db:           db,
	}
}

// Handle processes the transaction.created event
func (c *StockMovementConsumer) Handle(body []byte) error {
	var evt event.TransactionCreatedEvent

	if err := json.Unmarshal(body, &evt); err != nil {
		return err
	}

	if len(evt.Items) == 0 {
		return errors.New("transaction items empty")
	}

	return c.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range evt.Items {
			if err := c.stockUseCase.Out(
				tx,
				item.ProductID,
				item.Qty,
				evt.InvoiceNo,
			); err != nil {
				return err
			}
		}
		return nil
	})
}
