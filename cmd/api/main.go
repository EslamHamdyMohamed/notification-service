package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"notification-service/internal/adapters/http"
	"notification-service/internal/adapters/queue/rabbitmq"
	"notification-service/internal/adapters/storage/memory"
	"notification-service/internal/application"
)

func main() {
	// RabbitMQ
	mq, err := rabbitmq.NewRabbitMQ("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}

	// Repository
	repo := memory.NewRepository()

	// Use case
	sendUC := application.NewSendNotificationUseCase(repo, mq)

	// HTTP
	handler := http.NewHandler(sendUC)

	r := gin.Default()
	handler.RegisterRoutes(r)

	log.Println("API running on :8080")
	r.Run(":8080")
}
