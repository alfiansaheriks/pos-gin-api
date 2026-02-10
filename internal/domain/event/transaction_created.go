package event

type TransactionCreatedEvent struct {
	TransactionID uint   `json:"transaction_id"`
	InvoiceNo     string `json:"invoice_no"`
	Items         []Item `json:"items"`
}

type Item struct {
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Qty         int     `json:"qty"`
	Price       float64 `json:"price"`
}
