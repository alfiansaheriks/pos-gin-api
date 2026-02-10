package event

// Event names (topics/routing keys)
const (
	TransactionExchangeName     = "transaction.exchange"
	TransactionCreatedEventName = "transaction.created"
)

// Queue names for RabbitMQ
const (
	StockMovementQueueName = "stock_movement_queue"
	TelegramQueueName      = "telegram_notification_queue"
)

const (
	TelegramApiUrl = "https://api.telegram.org/bot"
)
