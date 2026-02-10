package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DbUrl       string
	Port        string
	RabbitMQUrl string

	TelegramBotToken string
	TelegramChatID   string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found, using environment variables")
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL environment variable is required")
	}

	rabbitMQUrl := os.Getenv("RABBITMQ_URL")
	if rabbitMQUrl == "" {
		log.Fatal("RABBITMQ_URL environment variable is required")
	}

	telegramBotToken := os.Getenv("BOT_TOKEN")
	if telegramBotToken == "" {
		log.Fatal("BOT_TOKEN environment variable is required")
	}

	telegramChatID := os.Getenv("CHAT_ID")
	if telegramChatID == "" {
		log.Fatal("CHAT_ID environment variable is required")
	}

	return &Config{
		DbUrl:            dbUrl,
		Port:             port,
		RabbitMQUrl:      rabbitMQUrl,
		TelegramBotToken: telegramBotToken,
		TelegramChatID:   telegramChatID,
	}
}
