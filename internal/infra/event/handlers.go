package event

import (
	"log"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/module/transaction"
)

func RegisterTransactionHandlers(dispatcher *event.Dispatcher) {
	dispatcher.Register("transaction.created", func(e event.Event) {
		ev := e.(transaction.TransactionCreated)

		log.Printf(
			"[EVENT] Transaction %s total %d",
			ev.InvoiceNo,
			ev.Total,
		)
	})
}
