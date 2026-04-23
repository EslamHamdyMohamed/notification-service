package mock

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"
)

type SMSProvider struct{}

func NewSMSProvider() *SMSProvider { return &SMSProvider{} }

func (p *SMSProvider) Name() string { return "mock-sms" }

func (p *SMSProvider) Send(ctx context.Context, to, subject, content string) error {
	time.Sleep(500 * time.Millisecond)

	if rand.Intn(10) < 3 {
		return fmt.Errorf("sms provider rate limit")
	}

	log.Printf("[SMS] sent to=%s content=%s", to, content)
	return nil
}
