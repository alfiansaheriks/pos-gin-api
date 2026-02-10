package event

import (
	"encoding/json"
	"pos-gin-api/internal/domain/event"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQPublisher struct {
	channel *amqp.Channel
}

func NewRabbitMQPublisher(channel *amqp.Channel) *RabbitMQPublisher {
	return &RabbitMQPublisher{
		channel: channel,
	}
}

func (p *RabbitMQPublisher) Publish(eventName string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return p.channel.Publish(
		event.TransactionExchangeName,
		eventName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
