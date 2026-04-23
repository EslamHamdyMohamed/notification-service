package mock

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"
)

type EmailProvider struct{}

func NewEmailProvider() *EmailProvider {
	return &EmailProvider{}
}

func (p *EmailProvider) Name() string { return "mock-email" }

func (p *EmailProvider) Send(ctx context.Context, to, subject, content string) error {
	time.Sleep(300 * time.Millisecond)

	// simulate random failure
	if rand.Intn(10) < 2 {
		// 20% failure rate
		return fmt.Errorf("email provider temporary failure")
	}

	log.Printf("[EMAIL] sent to=%s subject=%s", to, subject)
	return nil
}
