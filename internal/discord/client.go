package discord

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	arikawadiscord "github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/arikawa/v3/session"
	"github.com/ayn2op/arikawa/v3/state"
	"github.com/ayn2op/arikawa/v3/state/store/defaultstore"
	"github.com/ayn2op/arikawa/v3/utils/handler"
	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/arikawa/v3/utils/httputil/httpdriver"
	"github.com/ayn2op/ningen/v3"
	discordhttp "github.com/vitorpy/discordo-mcp/internal/http"
)

const readyTimeout = 15 * time.Second

type Client struct {
	state *ningen.State

	ready chan struct{}
	done  chan struct{}

	readyOnce sync.Once
	errMu     sync.RWMutex
	runErr    error
	timeout   time.Duration
}

// NewClient creates the same normal-user Discord session used by Discordo.
func NewClient(token string) *Client {
	id := gateway.NewIdentifier(gateway.IdentifyCommand{
		Token:      token,
		Properties: discordhttp.IdentifyProperties(),
	})

	session := session.NewCustom(id, discordhttp.NewClient(token), handler.New())
	baseState := state.NewFromSession(session, defaultstore.New())
	ningenState := ningen.FromState(baseState)
	ningenState.DontWaitForReady = true
	ningenState.StateLog = func(err error) {
		slog.Error("Discord state error", "error", err)
	}
	ningenState.OnRequest = append(
		ningenState.OnRequest,
		httputil.WithHeaders(discordhttp.Headers()),
		logRequest,
	)

	return &Client{
		state:   ningenState,
		ready:   make(chan struct{}),
		done:    make(chan struct{}),
		timeout: readyTimeout,
	}
}

func logRequest(request httpdriver.Request) error {
	if request, ok := request.(*httpdriver.DefaultRequest); ok {
		slog.Debug("Discord HTTP request", "method", request.Method, "url", request.URL)
	}
	return nil
}

// Run owns the Discord gateway session until ctx is cancelled or the gateway fails.
// It must be called exactly once.
func (c *Client) Run(ctx context.Context) (err error) {
	defer close(c.done)
	defer func() {
		if closeErr := c.state.Close(); closeErr != nil &&
			!errors.Is(closeErr, context.Canceled) &&
			!errors.Is(closeErr, session.ErrClosed) {
			slog.Warn("failed to close Discord session", "error", closeErr)
		}
	}()

	if err = c.state.Open(ctx); err != nil {
		c.setRunError(err)
		return err
	}
	c.readyOnce.Do(func() { close(c.ready) })

	err = c.state.Wait(ctx)
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		c.setRunError(err)
	}
	return err
}

func (c *Client) setRunError(err error) {
	c.errMu.Lock()
	c.runErr = err
	c.errMu.Unlock()
}

func (c *Client) connectionError() error {
	c.errMu.RLock()
	defer c.errMu.RUnlock()
	return c.runErr
}

func (c *Client) waitReady(ctx context.Context) error {
	if err := c.connectionError(); err != nil {
		return fmt.Errorf("Discord session failed: %w", err)
	}

	timer := time.NewTimer(c.timeout)
	defer timer.Stop()

	select {
	case <-c.ready:
		if err := c.connectionError(); err != nil {
			return fmt.Errorf("Discord session failed: %w", err)
		}
		return nil
	case <-c.done:
		if err := c.connectionError(); err != nil {
			return fmt.Errorf("Discord session failed: %w", err)
		}
		return errors.New("Discord session stopped before becoming ready")
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return errors.New("Discord session is not ready; retry this tool call")
	}
}

func (c *Client) CurrentUser(ctx context.Context) (User, error) {
	if err := c.waitReady(ctx); err != nil {
		return User{}, err
	}

	user, err := c.state.WithContext(ctx).Me()
	if err != nil {
		return User{}, fmt.Errorf("get current Discord user: %w", err)
	}
	return mapUser(*user), nil
}

func (c *Client) Guilds(ctx context.Context) ([]Guild, error) {
	if err := c.waitReady(ctx); err != nil {
		return nil, err
	}

	guilds, err := c.state.WithContext(ctx).Guilds()
	if err != nil {
		return nil, fmt.Errorf("list Discord guilds: %w", err)
	}
	slices.SortFunc(guilds, func(a, b arikawadiscord.Guild) int {
		if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
			return cmp
		}
		return compareSnowflakes(arikawadiscord.Snowflake(a.ID), arikawadiscord.Snowflake(b.ID))
	})

	result := make([]Guild, 0, len(guilds))
	for _, guild := range guilds {
		result = append(result, mapGuild(guild))
	}
	return result, nil
}

func (c *Client) Channels(ctx context.Context, guildID string) ([]Channel, error) {
	id, err := parseGuildID(guildID)
	if err != nil {
		return nil, err
	}
	if err := c.waitReady(ctx); err != nil {
		return nil, err
	}

	state := c.state.WithContext(ctx)
	channels, err := state.State.Channels(id)
	if err != nil {
		return nil, fmt.Errorf("list channels for guild %s: %w", guildID, err)
	}
	channels = slices.DeleteFunc(channels, func(channel arikawadiscord.Channel) bool {
		if channel.Type == arikawadiscord.GuildCategory {
			return false
		}
		return !state.HasPermissions(channel.ID, arikawadiscord.PermissionViewChannel)
	})
	slices.SortFunc(channels, compareChannels)

	result := make([]Channel, 0, len(channels))
	for _, channel := range channels {
		result = append(result, mapChannel(channel))
	}
	return result, nil
}

func (c *Client) DirectMessages(ctx context.Context) ([]Channel, error) {
	if err := c.waitReady(ctx); err != nil {
		return nil, err
	}

	channels, err := c.state.WithContext(ctx).PrivateChannels()
	if err != nil {
		return nil, fmt.Errorf("list Discord direct messages: %w", err)
	}
	slices.SortFunc(channels, func(a, b arikawadiscord.Channel) int {
		if a.LastMessageID != b.LastMessageID {
			return -compareSnowflakes(
				arikawadiscord.Snowflake(a.LastMessageID),
				arikawadiscord.Snowflake(b.LastMessageID),
			)
		}
		return -compareSnowflakes(arikawadiscord.Snowflake(a.ID), arikawadiscord.Snowflake(b.ID))
	})

	result := make([]Channel, 0, len(channels))
	for _, channel := range channels {
		result = append(result, mapChannel(channel))
	}
	return result, nil
}

func (c *Client) Channel(ctx context.Context, channelID string) (Channel, error) {
	id, err := parseChannelID(channelID)
	if err != nil {
		return Channel{}, err
	}
	if err := c.waitReady(ctx); err != nil {
		return Channel{}, err
	}

	state := c.state.WithContext(ctx)
	channel, err := state.Channel(id)
	if err != nil {
		return Channel{}, fmt.Errorf("get Discord channel %s: %w", channelID, err)
	}
	if channel.GuildID.IsValid() && !state.HasPermissions(channel.ID, arikawadiscord.PermissionViewChannel) {
		return Channel{}, fmt.Errorf("get Discord channel %s: missing view permission", channelID)
	}
	return mapChannel(*channel), nil
}

func (c *Client) Messages(ctx context.Context, channelID, before string, limit int) (MessagePage, error) {
	id, err := parseChannelID(channelID)
	if err != nil {
		return MessagePage{}, err
	}
	if limit < 1 || limit > 100 {
		return MessagePage{}, fmt.Errorf("limit must be between 1 and 100, got %d", limit)
	}

	var beforeID arikawadiscord.MessageID
	if before != "" {
		beforeID, err = parseMessageID("before", before)
		if err != nil {
			return MessagePage{}, err
		}
	}
	if err := c.waitReady(ctx); err != nil {
		return MessagePage{}, err
	}

	state := c.state.WithContext(ctx)
	if err := assertVisibleChannel(state, id); err != nil {
		return MessagePage{}, err
	}

	var messages []arikawadiscord.Message
	if before == "" {
		messages, err = state.Messages(id, uint(limit))
	} else {
		messages, err = state.MessagesBefore(id, beforeID, uint(limit))
	}
	if err != nil {
		return MessagePage{}, fmt.Errorf("list messages for channel %s: %w", channelID, err)
	}
	return mapMessagePage(messages, limit), nil
}

func mapMessagePage(messages []arikawadiscord.Message, limit int) MessagePage {
	if len(messages) > limit {
		messages = messages[:limit]
	}

	page := MessagePage{Messages: make([]Message, 0, len(messages))}
	for i := len(messages) - 1; i >= 0; i-- {
		page.Messages = append(page.Messages, mapMessage(messages[i]))
	}
	if len(messages) == limit {
		page.NextBefore = messages[len(messages)-1].ID.String()
	}
	return page
}

func (c *Client) Message(ctx context.Context, channelID, messageID string) (Message, error) {
	channel, err := parseChannelID(channelID)
	if err != nil {
		return Message{}, err
	}
	message, err := parseMessageID("message_id", messageID)
	if err != nil {
		return Message{}, err
	}
	if err := c.waitReady(ctx); err != nil {
		return Message{}, err
	}

	state := c.state.WithContext(ctx)
	if err := assertVisibleChannel(state, channel); err != nil {
		return Message{}, err
	}
	result, err := state.Message(channel, message)
	if err != nil {
		return Message{}, fmt.Errorf("get Discord message %s in channel %s: %w", messageID, channelID, err)
	}
	return mapMessage(*result), nil
}

func assertVisibleChannel(state *ningen.State, id arikawadiscord.ChannelID) error {
	channel, err := state.Channel(id)
	if err != nil {
		return fmt.Errorf("get Discord channel %s: %w", id, err)
	}
	if channel.GuildID.IsValid() && !state.HasPermissions(id, arikawadiscord.PermissionViewChannel) {
		return fmt.Errorf("get Discord channel %s: missing view permission", id)
	}
	return nil
}

func parseGuildID(value string) (arikawadiscord.GuildID, error) {
	id, err := parseSnowflake("guild_id", value)
	return arikawadiscord.GuildID(id), err
}

func parseChannelID(value string) (arikawadiscord.ChannelID, error) {
	id, err := parseSnowflake("channel_id", value)
	return arikawadiscord.ChannelID(id), err
}

func parseMessageID(field, value string) (arikawadiscord.MessageID, error) {
	id, err := parseSnowflake(field, value)
	return arikawadiscord.MessageID(id), err
}

func parseSnowflake(field, value string) (arikawadiscord.Snowflake, error) {
	id, err := arikawadiscord.ParseSnowflake(value)
	if err != nil || !id.IsValid() {
		return 0, fmt.Errorf("%s must be a valid Discord snowflake", field)
	}
	return id, nil
}

func compareSnowflakes(a, b arikawadiscord.Snowflake) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func compareChannels(a, b arikawadiscord.Channel) int {
	if a.Position != b.Position {
		return a.Position - b.Position
	}
	return compareSnowflakes(arikawadiscord.Snowflake(a.ID), arikawadiscord.Snowflake(b.ID))
}
