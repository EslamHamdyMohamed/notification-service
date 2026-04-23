package domain

import (
	"time"

	"github.com/google/uuid"
)

type NotificationID string
type UserID string

type Channel string

const (
	ChannelEmail   Channel = "email"
	ChannelSMS     Channel = "sms"
	ChannelPush    Channel = "push"
	ChannelWebhook Channel = "webhook"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusSent     Status = "sent"
	StatusFailed   Status = "failed"
	StatusRetrying Status = "retrying"
)

type Notification struct {
	ID        NotificationID
	UserID    UserID
	Channel   Channel
	Subject   string
	Content   string
	Status    Status
	Retries   int
	CreatedAt time.Time
}

func NewNotification(userID UserID, channel Channel, subject, content string) *Notification {
	return &Notification{
		ID:        NotificationID(uuid.New().String()),
		UserID:    userID,
		Channel:   channel,
		Subject:   subject,
		Content:   content,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
}
