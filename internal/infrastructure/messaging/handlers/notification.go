package handlers

import (
	"encoding/json"
	"fmt"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/infrastructure/notification"
)

type TelegramNotificationConsumer struct {
	telegram *notification.TelegramClient
}

func NewTelegramNotificationConsumer(telegram *notification.TelegramClient) *TelegramNotificationConsumer {
	return &TelegramNotificationConsumer{telegram: telegram}
}

func (c *TelegramNotificationConsumer) Handle(body []byte) error {
	var evt event.TransactionCreatedEvent

	if err := json.Unmarshal(body, &evt); err != nil {
		return err
	}

	message := c.buildMessage(evt)

	return c.telegram.SendMessage(message)
}

func (c *TelegramNotificationConsumer) buildMessage(
	evt event.TransactionCreatedEvent,
) string {
	msg := fmt.Sprintf(
		"🧾 *New Transaction*\n\n"+
			"Transaction ID: %d\n"+
			"Total Item: %d\n"+
			"Invoice No: %s\n\n",
		evt.TransactionID,
		len(evt.Items),
		evt.InvoiceNo,
	)

	for _, item := range evt.Items {
		msg += fmt.Sprintf(
			"%s\nQty: %d \nPrice: Rp %.0f \nSubtotal: Rp %.0f\n\n",
			item.ProductName,
			item.Qty,
			item.Price,
			float64(item.Qty)*item.Price,
		)
	}

	return msg
}
