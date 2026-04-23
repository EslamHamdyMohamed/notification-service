package application

import (
	"context"
	"encoding/json"

	"notification-service/internal/domain"
	"notification-service/internal/ports"
)

type SendNotificationUseCase struct {
	repo ports.NotificationRepository
	mq   ports.MessageQueue
}

func NewSendNotificationUseCase(r ports.NotificationRepository, mq ports.MessageQueue) *SendNotificationUseCase {
	return &SendNotificationUseCase{repo: r, mq: mq}
}

func (uc *SendNotificationUseCase) Execute(ctx context.Context, n *domain.Notification) error {
	// save in DB
	if err := uc.repo.Save(ctx, n); err != nil {
		return err
	}

	// publish event to queue
	payload, _ := json.Marshal(n)
	return uc.mq.Publish(ctx, "notifications.send", payload)
}
