// Package mail sends the site's emails: contact form messages and alerts.
// In production it goes through Amazon SES (credentials from the ECS task
// role); without MAIL_FROM it only logs, so local runs need no AWS.
package mail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

// Msg is a plain-text email.
type Msg struct {
	To      string
	ReplyTo string // optional
	Subject string
	Text    string
}

// Sender delivers a message.
type Sender interface {
	Send(ctx context.Context, m Msg) error
}

// ErrNoRecipient is returned for a message without a To address.
var ErrNoRecipient = errors.New("mail: no recipient")

// SES sends through Amazon SES v2.
type SES struct {
	from   string
	client *sesv2.Client
}

// NewSES loads AWS credentials the default way (the ECS task role in
// production, ~/.aws or env vars locally). Region: AWS_REGION, else
// eu-central-1.
func NewSES(ctx context.Context, from string) (*SES, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("aws config: %w", err)
	}
	if cfg.Region == "" {
		cfg.Region = "eu-central-1"
	}
	return &SES{from: from, client: sesv2.NewFromConfig(cfg)}, nil
}

func (s *SES) Send(ctx context.Context, m Msg) error {
	if m.To == "" {
		return ErrNoRecipient
	}
	in := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.from),
		Destination:      &types.Destination{ToAddresses: []string{m.To}},
		Content: &types.EmailContent{Simple: &types.Message{
			Subject: &types.Content{Data: aws.String(oneLine(m.Subject)), Charset: aws.String("UTF-8")},
			Body:    &types.Body{Text: &types.Content{Data: aws.String(m.Text), Charset: aws.String("UTF-8")}},
		}},
	}
	if m.ReplyTo != "" {
		in.ReplyToAddresses = []string{m.ReplyTo}
	}
	_, err := s.client.SendEmail(ctx, in)
	return err
}

// Log only logs messages (local development).
type Log struct{}

func (Log) Send(_ context.Context, m Msg) error {
	if m.To == "" {
		return ErrNoRecipient
	}
	slog.Info("mail (not sent, MAIL_FROM unset)", "to", m.To, "reply_to", m.ReplyTo, "subject", m.Subject, "text", m.Text)
	return nil
}

// oneLine keeps header values on one line.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 150 {
		s = string(r[:150]) + "…"
	}
	return s
}

// Notifier sends alerts in the background so requests never wait on SES.
// The queue is bounded and so is the send rate (SES's sandbox allows 200 a
// day): beyond PerHour or PerDay alerts are dropped and logged.
type Notifier struct {
	sender  Sender
	to      func() string // recipient, read at send time
	queue   chan Msg
	perHour int
	perDay  int

	mu   sync.Mutex
	sent []time.Time // within the last 24h
	now  func() time.Time
}

const (
	defaultPerHour = 20
	defaultPerDay  = 60
)

// NewNotifier sends to to() (skipped when it returns "").
func NewNotifier(sender Sender, to func() string) *Notifier {
	return &Notifier{
		sender: sender, to: to, queue: make(chan Msg, 32),
		perHour: defaultPerHour, perDay: defaultPerDay, now: time.Now,
	}
}

// Run delivers queued alerts until ctx is done.
func (n *Notifier) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-n.queue:
			sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			if err := n.sender.Send(sctx, m); err != nil {
				slog.Error("send alert", "subject", m.Subject, "err", err)
			}
			cancel()
		}
	}
}

// Notify queues an alert without blocking.
func (n *Notifier) Notify(subject, text string) {
	if n == nil {
		return
	}
	to := n.to()
	if to == "" {
		return
	}
	if !n.allow() {
		slog.Warn("alert dropped: rate cap", "subject", subject)
		return
	}
	select {
	case n.queue <- Msg{To: to, Subject: subject, Text: text}:
	default:
		slog.Warn("alert dropped: queue full", "subject", subject)
	}
}

// allow counts a send against the hourly and daily caps.
func (n *Notifier) allow() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := n.now()
	keep := n.sent[:0]
	hour := 0
	for _, t := range n.sent {
		if now.Sub(t) < 24*time.Hour {
			keep = append(keep, t)
			if now.Sub(t) < time.Hour {
				hour++
			}
		}
	}
	n.sent = keep
	if hour >= n.perHour || len(n.sent) >= n.perDay {
		return false
	}
	n.sent = append(n.sent, now)
	return true
}
