package ports

import "context"

type MessageQueue interface {
	Publish(ctx context.Context, topic string, payload []byte) error
	Consume(ctx context.Context, topic string, handler func([]byte) error) error
}
