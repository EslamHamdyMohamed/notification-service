package ports

import "context"

type Provider interface {
	Send(ctx context.Context, to string, subject string, content string) error
	Name() string
}
