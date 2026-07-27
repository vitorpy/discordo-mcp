package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ayn2op/arikawa/v3/utils/ws"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vitorpy/discordo-mcp/internal/consts"
	discordapi "github.com/vitorpy/discordo-mcp/internal/discord"
	"github.com/vitorpy/discordo-mcp/internal/logger"
	"github.com/vitorpy/discordo-mcp/internal/mcpserver"
)

type options struct {
	logPath string
	level   slog.Level
	version bool
}

func Run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) error {
	opts, err := parseOptions(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if opts.version {
		fmt.Fprintln(stdout, consts.Version)
		return nil
	}

	token := getenv("DISCORDO_TOKEN")
	if token == "" {
		return errors.New("DISCORDO_TOKEN is required")
	}

	logFile, err := logger.Load(opts.logPath, opts.level)
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	defer logFile.Close()

	client := discordapi.NewClient(token)
	server := mcpserver.New(client, consts.Version)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	type result struct {
		component string
		err       error
	}
	results := make(chan result, 2)
	go func() {
		results <- result{component: "Discord session", err: client.Run(runCtx)}
	}()
	go func() {
		results <- result{component: "MCP server", err: server.Run(runCtx, &mcp.StdioTransport{})}
	}()

	first := <-results
	cancel()
	second := <-results

	if ctx.Err() != nil {
		return nil
	}
	if err := meaningfulError(first.err); err != nil {
		return fmt.Errorf("%s: %w", first.component, err)
	}
	if first.component == "Discord session" {
		if err := meaningfulError(second.err); err != nil {
			return fmt.Errorf("%s: %w", second.component, err)
		}
	}
	return nil
}

func parseOptions(args []string, stderr io.Writer) (options, error) {
	flags := flag.NewFlagSet(consts.Name, flag.ContinueOnError)
	flags.SetOutput(stderr)

	logPath := flags.String("log-path", logger.DefaultPath(), "path of the log file")
	logLevel := flags.String("log-level", "info", "log level: debug, info, warn, or error")
	version := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}

	var level slog.Level
	switch *logLevel {
	case "debug":
		ws.EnableRawEvents = true
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return options{}, fmt.Errorf("invalid --log-level %q: use debug, info, warn, or error", *logLevel)
	}

	return options{
		logPath: *logPath,
		level:   level,
		version: *version,
	}, nil
}

func meaningfulError(err error) error {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}

func Main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := Run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, consts.Name+":", err)
		os.Exit(1)
	}
}
