package main

import (
	"context"
	"log"
	"queue-api/internal/app"
)

func main() {
	
	app, err := app.NewApp()
	if err != nil {
		log.Fatalf("failed to create the app: %e", err)
	}
	
	if err := app.Start(context.TODO()); err != nil {
		log.Fatalf("failed to start the app: %e", err)
	}
}
