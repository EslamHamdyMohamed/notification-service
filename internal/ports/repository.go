package ports

import (
	"context"

	"notification-service/internal/domain"
)

type NotificationRepository interface {
	Save(ctx context.Context, n *domain.Notification) error
	UpdateStatus(ctx context.Context, id domain.NotificationID, status domain.Status) error
}
