package notification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type TelegramClient struct {
	botToken string
	chatID   string
}

func NewTelegramClient(botToken, chatID string) *TelegramClient {
	return &TelegramClient{
		botToken: botToken,
		chatID:   chatID,
	}
}

func (t *TelegramClient) SendMessage(message string) error {
	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/sendMessage",
		t.botToken,
	)

	payload := map[string]string{
		"chat_id": t.chatID,
		"text":    message,
	}

	body, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram api error: %s", resp.Status)
	}

	return nil
}
