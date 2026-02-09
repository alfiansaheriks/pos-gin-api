package transaction

import "time"

type TransactionCreated struct {
	TransactionId uint
	InvoiceNo     string
	Total         int64
	occurredAt    time.Time
}

func NewTransactionCreated(
	id uint,
	invoice string,
	total int64,
) TransactionCreated {
	return TransactionCreated{
		TransactionId: id,
		InvoiceNo:     invoice,
		Total:         total,
		occurredAt:    time.Now(),
	}
}

func (e TransactionCreated) EventName() string {
	return "transaction.created"
}

func (e TransactionCreated) OccurredAt() time.Time {
	return e.occurredAt
}
