package transaction

import (
	"fmt"
	"math"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/models"
	"pos-gin-api/internal/module/products"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	repo        *Repository
	db          *gorm.DB
	productRepo *products.Repository
	eventBus    event.EventBus
}

func NewService(repo *Repository, db *gorm.DB, productRepo *products.Repository, eventbus event.EventBus) *Service {
	return &Service{
		repo:        repo,
		db:          db,
		productRepo: productRepo,
		eventBus:    eventbus,
	}
}

func (s *Service) Create(req CreateTransactionRequest) (*models.Transaction, error) {
	var trx *models.Transaction

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var total int64
		var items []models.TransactionItem

		for _, item := range req.Items {
			p, err := s.productRepo.FindByID(item.ProductID)
			if err != nil {
				return fmt.Errorf("product with ID %d not found: %w", item.ProductID, err)
			}

			subtotal := int64(item.Qty) * p.Price
			total += subtotal

			items = append(items, models.TransactionItem{
				ProductID: p.ID,
				Qty:       item.Qty,
				Price:     p.Price,
				Subtotal:  subtotal,
			})
		}

		t := &models.Transaction{
			InvoiceNo:   generateInvoiceNo(),
			TotalAmount: total,
		}

		if err := s.repo.CreateTx(tx, t); err != nil {
			return err
		}

		for i := range items {
			items[i].TransactionID = t.ID
		}

		if err := s.repo.CreateItemsTx(tx, items); err != nil {
			return err
		}

		trx = t
		return nil
	})

	if err != nil {
		return nil, err
	}

	eventItems := make([]event.Item, len(req.Items))
	for i, item := range req.Items {
		eventItems[i] = event.Item{
			ProductID: item.ProductID,
			Qty:       item.Qty,
		}
	}

	err = s.eventBus.Publish(
		event.TransactionCreatedEventName,
		event.TransactionCreatedEvent{
			TransactionID: trx.ID,
			InvoiceNo:     trx.InvoiceNo,
			Items:         eventItems,
		},
	)

	if err != nil {
		return nil, err
	}

	return trx, nil
}

func generateInvoiceNo() string {
	timestamp := time.Now().UnixNano() / int64(math.Pow10(6))
	return "INV" + fmt.Sprintf("%d", timestamp)
}
