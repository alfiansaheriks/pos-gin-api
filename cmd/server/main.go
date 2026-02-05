package main

import (
	"log"
	"pos-gin-api/internal/app"
)

func main() {
	a, err := app.NewApp()
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	if err := a.Run(); err != nil {
		log.Fatalf("Failed to run app: %v", err)
	}
}
