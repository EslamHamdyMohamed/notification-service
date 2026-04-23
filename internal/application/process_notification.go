package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"notification-service/internal/domain"
	"notification-service/internal/ports"
)

type ProcessNotificationUseCase struct {
	repo      ports.NotificationRepository
	providers map[domain.Channel]ports.Provider
}

func NewProcessNotificationUseCase(
	repo ports.NotificationRepository,
	providers map[domain.Channel]ports.Provider,
) *ProcessNotificationUseCase {
	return &ProcessNotificationUseCase{
		repo:      repo,
		providers: providers,
	}
}

func (uc *ProcessNotificationUseCase) Execute(ctx context.Context, payload []byte) error {
	var n domain.Notification
	if err := json.Unmarshal(payload, &n); err != nil {
		return err
	}

	provider, ok := uc.providers[n.Channel]
	if !ok {
		return errors.New("no provider for channel " + string(n.Channel))
	}

	// Simulated recipient (later from user service)
	recipient := "user@example.com"

	err := provider.Send(ctx, recipient, n.Subject, n.Content)
	if err != nil {
		n.Retries++
		n.Status = domain.StatusRetrying
		uc.repo.UpdateStatus(ctx, n.ID, n.Status)
		return fmt.Errorf("provider failed: %w", err)
	}

	n.Status = domain.StatusSent
	return uc.repo.UpdateStatus(ctx, n.ID, n.Status)
}
