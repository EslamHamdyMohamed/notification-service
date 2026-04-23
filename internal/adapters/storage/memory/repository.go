package memory

import (
	"context"
	"sync"

	"notification-service/internal/domain"
)

type Repository struct {
	mu   sync.RWMutex
	data map[domain.NotificationID]*domain.Notification
}

func NewRepository() *Repository {
	return &Repository{
		data: make(map[domain.NotificationID]*domain.Notification),
	}
}

func (r *Repository) Save(ctx context.Context, n *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[n.ID] = n
	return nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id domain.NotificationID, status domain.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if n, ok := r.data[id]; ok {
		n.Status = status
	}
	return nil
}
