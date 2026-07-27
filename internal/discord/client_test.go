package discord

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	arikawadiscord "github.com/ayn2op/arikawa/v3/discord"
)

func TestWaitReady(t *testing.T) {
	client := &Client{
		ready:   make(chan struct{}),
		done:    make(chan struct{}),
		timeout: time.Second,
	}
	close(client.ready)

	if err := client.waitReady(context.Background()); err != nil {
		t.Fatalf("waitReady() error = %v", err)
	}
}

func TestWaitReadyTimeoutIsRetryable(t *testing.T) {
	client := &Client{
		ready:   make(chan struct{}),
		done:    make(chan struct{}),
		timeout: time.Millisecond,
	}

	err := client.waitReady(context.Background())
	if err == nil || !strings.Contains(err.Error(), "retry") {
		t.Fatalf("waitReady() error = %v, want retryable message", err)
	}
}

func TestWaitReadyReportsConnectionFailure(t *testing.T) {
	client := &Client{
		ready:   make(chan struct{}),
		done:    make(chan struct{}),
		timeout: time.Second,
	}
	client.setRunError(errors.New("gateway rejected authentication"))

	err := client.waitReady(context.Background())
	if err == nil || !strings.Contains(err.Error(), "gateway rejected authentication") {
		t.Fatalf("waitReady() error = %v", err)
	}
}

func TestParseSnowflake(t *testing.T) {
	for _, value := range []string{"", "0", "null", "not-a-number"} {
		if _, err := parseSnowflake("channel_id", value); err == nil {
			t.Fatalf("parseSnowflake(%q) succeeded", value)
		}
	}

	id, err := parseSnowflake("channel_id", "123456789")
	if err != nil {
		t.Fatalf("parseSnowflake() error = %v", err)
	}
	if id.String() != "123456789" {
		t.Fatalf("parseSnowflake() = %s", id)
	}
}

func TestMessagesValidatesInputsBeforeReadiness(t *testing.T) {
	client := &Client{
		ready:   make(chan struct{}),
		done:    make(chan struct{}),
		timeout: time.Second,
	}

	if _, err := client.Messages(context.Background(), "123", "", 101); err == nil ||
		!strings.Contains(err.Error(), "limit") {
		t.Fatalf("Messages() limit error = %v", err)
	}
	if _, err := client.Messages(context.Background(), "123", "invalid", 50); err == nil ||
		!strings.Contains(err.Error(), "before") {
		t.Fatalf("Messages() before error = %v", err)
	}
}

func TestMapMessagePageOrdersAndPaginatesWithoutMutatingInput(t *testing.T) {
	messages := []arikawadiscord.Message{
		{ID: 300, ChannelID: 100},
		{ID: 200, ChannelID: 100},
		{ID: 100, ChannelID: 100},
	}

	page := mapMessagePage(messages, 2)
	if len(page.Messages) != 2 || page.Messages[0].ID != "200" || page.Messages[1].ID != "300" {
		t.Fatalf("mapMessagePage() messages = %#v", page.Messages)
	}
	if page.NextBefore != "200" {
		t.Fatalf("mapMessagePage() next_before = %q", page.NextBefore)
	}
	if messages[0].ID != 300 || messages[1].ID != 200 || messages[2].ID != 100 {
		t.Fatalf("mapMessagePage() mutated input = %#v", messages)
	}

	lastPage := mapMessagePage(messages[2:], 2)
	if lastPage.NextBefore != "" {
		t.Fatalf("last page next_before = %q", lastPage.NextBefore)
	}
}
