package mail

import (
	"context"
	"sync"
	"testing"
	"time"
)

type capture struct {
	mu   sync.Mutex
	msgs []Msg
}

func (c *capture) Send(_ context.Context, m Msg) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.msgs = append(c.msgs, m)
	return nil
}

func TestNotifierCaps(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	n := NewNotifier(&capture{}, func() string { return "me@example.com" })
	n.now = func() time.Time { return now }
	n.perHour, n.perDay = 2, 3

	if !n.allow() || !n.allow() {
		t.Fatal("first two should pass")
	}
	if n.allow() {
		t.Fatal("hourly cap not enforced")
	}
	now = now.Add(61 * time.Minute)
	if !n.allow() {
		t.Fatal("hourly cap should reset")
	}
	if n.allow() {
		t.Fatal("daily cap not enforced")
	}
	now = now.Add(24 * time.Hour)
	if !n.allow() {
		t.Fatal("daily cap should reset")
	}
}

func TestNotifierDelivers(t *testing.T) {
	c := &capture{}
	to := ""
	n := NewNotifier(c, func() string { return to })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go n.Run(ctx)

	n.Notify("skipped", "no recipient")
	to = "me@example.com"
	n.Notify("hello", "body")

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		got := len(c.msgs)
		c.mu.Unlock()
		if got > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.msgs) != 1 || c.msgs[0].Subject != "hello" || c.msgs[0].To != "me@example.com" {
		t.Fatalf("got %+v", c.msgs)
	}
}

func TestNilNotifier(t *testing.T) {
	var n *Notifier
	n.Notify("x", "y") // must not panic
}

func TestOneLine(t *testing.T) {
	if got := oneLine("a\r\nb\tc"); got != "a b c" {
		t.Fatalf("got %q", got)
	}
}
