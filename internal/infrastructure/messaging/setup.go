package event

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/infrastructure/messaging/handlers"
	"pos-gin-api/internal/infrastructure/notification"
)

// EventSetup handles initialization of event bus, publishers, and consumers
type EventSetup struct {
	channel    *amqp.Channel
	connection *amqp.Connection
	publisher  *RabbitMQPublisher
	consumer   *RabbitMQConsumer
}

// NewEventSetup creates and initializes the event infrastructure
func NewEventSetup(rabbitMQUrl string) (*EventSetup, error) {
	conn, err := amqp.Dial(rabbitMQUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open RabbitMQ channel: %w", err)
	}

	// Declare queues and exchanges
	if err := declareQueues(ch); err != nil {
		return nil, fmt.Errorf("failed to declare queues: %w", err)
	}

	return &EventSetup{
		channel:    ch,
		connection: conn,
		publisher:  NewRabbitMQPublisher(ch),
		consumer:   NewRabbitMQConsumer(ch),
	}, nil
}

// RegisterConsumers registers all event consumers
func (es *EventSetup) RegisterConsumers(
	stockUseCase *usecases.StockMovementUseCase,
	telegram *notification.TelegramClient,
	db *gorm.DB,
) error {
	stockConsumer := handlers.NewStockMovementConsumer(stockUseCase, db)
	telegramConsumer := handlers.NewTelegramNotificationConsumer(telegram)

	go func() {
		if err := es.consumer.Consume(
			event.StockMovementQueueName,
			stockConsumer.Handle,
		); err != nil {
			log.Printf("stock movement consumer error: %v", err)
		}
	}()

	go func() {
		if err := es.consumer.Consume(
			event.TelegramQueueName,
			telegramConsumer.Handle,
		); err != nil {
			log.Printf("telegram consumer error: %v", err)
		}
	}()

	return nil
}

// GetPublisher returns the event publisher
func (es *EventSetup) GetPublisher() *RabbitMQPublisher {
	return es.publisher
}

// Close closes the RabbitMQ connection
func (es *EventSetup) Close() error {
	if es.channel != nil {
		if err := es.channel.Close(); err != nil {
			return err
		}
	}
	if es.connection != nil {
		if err := es.connection.Close(); err != nil {
			return err
		}
	}
	return nil
}

// declareQueues declares all required RabbitMQ queues
func declareQueues(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(
		event.TransactionExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return err
	}

	queues := []string{
		event.StockMovementQueueName,
		event.TelegramQueueName,
	}

	for _, q := range queues {
		queue, err := ch.QueueDeclare(
			q,
			true,
			false,
			false,
			false,
			nil,
		)

		if err != nil {
			return err
		}

		if err := ch.QueueBind(
			queue.Name,
			"transaction.*",
			event.TransactionExchangeName,
			false,
			nil,
		); err != nil {
			return err
		}
	}

	return nil
}
