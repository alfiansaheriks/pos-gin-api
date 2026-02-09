package event

const TransactionCreatedEventName = "transaction.created"

type TransactionCreatedEvent struct {
	TransactionID uint   `json:"transaction_id"`
	InvoiceNo     string `json:"invoice_no"`
	Items         []Item `json:"items"`
}

type Item struct {
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`
}
