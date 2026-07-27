package app

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/vitorpy/discordo-mcp/internal/consts"
)

func TestRunRequiresToken(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(context.Background(), nil, func(string) string { return "" }, &stdout, &stderr)
	if err == nil || err.Error() != "DISCORDO_TOKEN is required" {
		t.Fatalf("Run() error = %v, want DISCORDO_TOKEN requirement", err)
	}
}

func TestRunVersionDoesNotRequireToken(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(context.Background(), []string{"--version"}, func(string) string { return "" }, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got := strings.TrimSpace(stdout.String()); got != consts.Version {
		t.Fatalf("version output = %q, want %q", got, consts.Version)
	}
	if stderr.Len() != 0 {
		t.Fatalf("version stderr = %q", stderr.String())
	}
}

func TestRunHelpDoesNotRequireToken(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(context.Background(), []string{"--help"}, func(string) string { return "" }, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(stderr.String(), "-log-level") {
		t.Fatalf("help output = %q", stderr.String())
	}
}

func TestParseOptions(t *testing.T) {
	var stderr bytes.Buffer
	opts, err := parseOptions([]string{"--log-path", "/tmp/test.log", "--log-level", "warn"}, &stderr)
	if err != nil {
		t.Fatalf("parseOptions() error = %v", err)
	}
	if opts.logPath != "/tmp/test.log" || opts.level != slog.LevelWarn {
		t.Fatalf("parseOptions() = %#v", opts)
	}

	_, err = parseOptions([]string{"--log-level", "verbose"}, &stderr)
	if err == nil {
		t.Fatal("parseOptions() accepted invalid log level")
	}
}
