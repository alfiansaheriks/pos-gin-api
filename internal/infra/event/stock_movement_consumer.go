package event

import (
	"encoding/json"
	"errors"
	"pos-gin-api/internal/module/stockmovement"

	domainevent "pos-gin-api/internal/domain/event"

	"gorm.io/gorm"
)

type StockMovementConsumer struct {
	stockService *stockmovement.Service
	db           *gorm.DB
}

func NewStockMovementConsumer(stockService *stockmovement.Service, db *gorm.DB) *StockMovementConsumer {
	return &StockMovementConsumer{
		stockService: stockService,
		db:           db,
	}
}

func (c *StockMovementConsumer) Handle(body []byte) error {
	var evt domainevent.TransactionCreatedEvent

	if err := json.Unmarshal(body, &evt); err != nil {
		return err
	}

	if len(evt.Items) == 0 {
		return errors.New("transaction items empty")
	}

	return c.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range evt.Items {
			if err := c.stockService.Out(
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
