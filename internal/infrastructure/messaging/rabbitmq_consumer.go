package event

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConsumer struct {
	channel *amqp.Channel
}

func NewRabbitMQConsumer(channel *amqp.Channel) *RabbitMQConsumer {
	return &RabbitMQConsumer{
		channel: channel,
	}
}

func (c *RabbitMQConsumer) Consume(queueName string, handler func([]byte) error) error {
	msgs, err := c.channel.Consume(
		queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				log.Println("consumer error:", err)
				// Don't requeue on error - acknowledge and move on
				// to prevent infinite retry loops
				_ = msg.Ack(false)
				continue
			}

			_ = msg.Ack(false)
		}
	}()

	return nil
}
