package dto

import (
	"pos-gin-api/internal/domain/entities"
)

type TransactionResponse struct {
	ID        uint   `json:"id"`
	InvoiceNo string `json:"invoice_no"`
	Total     int64  `json:"total_amount"`
}

func ToTransactionResponse(transaction *entities.Transaction) *TransactionResponse {
	return &TransactionResponse{
		ID:        transaction.ID,
		InvoiceNo: transaction.InvoiceNo,
		Total:     transaction.TotalAmount,
	}
}

func ToTransactionResponses(transactions []entities.Transaction) []TransactionResponse {
	responses := make([]TransactionResponse, len(transactions))
	for i, transaction := range transactions {
		resp := ToTransactionResponse(&transaction)
		responses[i] = *resp
	}
	return responses
}
