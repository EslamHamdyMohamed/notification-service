package main

import (
	"context"
	"log"
	"notification-service/internal/ports"

	"notification-service/internal/adapters/providers/mock"
	"notification-service/internal/adapters/queue/rabbitmq"
	"notification-service/internal/adapters/storage/memory"
	"notification-service/internal/application"
	"notification-service/internal/domain"
)

func main() {
	ctx := context.Background()

	mq, err := rabbitmq.NewRabbitMQ("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}

	repo := memory.NewRepository()

	providers := map[domain.Channel]ports.Provider{
		domain.ChannelEmail: mock.NewEmailProvider(),
		domain.ChannelSMS:   mock.NewSMSProvider(),
	}

	processUC := application.NewProcessNotificationUseCase(repo, providers)

	log.Println("Worker listening...")

	err = mq.Consume(ctx, "notifications.send", func(payload []byte) error {
		return processUC.Execute(ctx, payload)
	})

	if err != nil {
		log.Fatal(err)
	}

	select {} // block forever
}
