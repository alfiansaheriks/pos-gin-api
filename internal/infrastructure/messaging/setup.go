package event

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/domain/event"
	"pos-gin-api/internal/infrastructure/messaging/handlers"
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
	db *gorm.DB,
) error {
	// Register stock movement consumer
	stockConsumer := handlers.NewStockMovementConsumer(stockUseCase, db)

	go func() {
		if err := es.consumer.Consume(
			event.TransactionCreatedEventName,
			stockConsumer.Handle,
		); err != nil {
			log.Printf("failed to start stock movement consumer: %v", err)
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
	queues := []string{
		event.TransactionCreatedEventName,
	}

	for _, queue := range queues {
		_, err := ch.QueueDeclare(
			queue,
			true,  // durable
			false, // delete when unused
			false, // exclusive
			false, // no-wait
			nil,   // arguments
		)
		if err != nil {
			return err
		}
	}

	return nil
}
