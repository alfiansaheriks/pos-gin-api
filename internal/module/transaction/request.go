package transaction

type CreateTransactionRequest struct {
	Items []TransactionItemRequest `json:"items" binding:"required,min=1"`
}

type TransactionItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Qty       int  `json:"qty" binding:"required,gt=0"`
}
