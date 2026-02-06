package transaction

import (
	"errors"
	"fmt"
	"math"
	"pos-gin-api/internal/models"
	"pos-gin-api/internal/module/products"
	"pos-gin-api/internal/module/stockmovement"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	repo         *Repository
	db           *gorm.DB
	productRepo  *products.Repository
	stockService *stockmovement.Service
}

func NewService(repo *Repository, db *gorm.DB, productRepo *products.Repository, stockService *stockmovement.Service) *Service {
	return &Service{
		repo:         repo,
		db:           db,
		productRepo:  productRepo,
		stockService: stockService,
	}
}

func (s *Service) Create(req CreateTransactionRequest) (*models.Transaction, error) {
	var result *models.Transaction

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var total int
		var items []models.TransactionItem

		for _, item := range req.Items {
			p, err := s.productRepo.FindByID(item.ProductID)
			if err != nil {
				return errors.New("product not found")
			}

			subtotal := item.Qty * int(p.Price)
			total += subtotal

			items = append(items, models.TransactionItem{
				ProductID: p.ID,
				Qty:       item.Qty,
				Price:     p.Price,
				Subtotal:  int64(subtotal),
			})
		}

		trx := &models.Transaction{
			InvoiceNo:   generateInvoiceNo(),
			TotalAmount: int64(total),
		}

		if err := s.repo.CreateTx(tx, trx); err != nil {
			return err
		}

		for i := range items {
			items[i].TransactionID = trx.ID

			if err := s.stockService.CreateWithTx(tx, stockmovement.CreateStockMovementRequest{
				ProductID: items[i].ProductID,
				Type:      "OUT",
				Quantity:  items[i].Qty,
			}); err != nil {
				return err
			}
		}

		if err := s.repo.CreateItemsTx(tx, items); err != nil {
			return err
		}

		result = trx
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func generateInvoiceNo() string {
	timestamp := time.Now().UnixNano() / int64(math.Pow10(6))
	return "INV" + fmt.Sprintf("%d", timestamp)
}
