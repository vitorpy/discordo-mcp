package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	discordapi "github.com/vitorpy/discordo-mcp/internal/discord"
)

type EmptyInput struct{}

type GuildInput struct {
	GuildID string `json:"guild_id" jsonschema:"Discord guild snowflake"`
}

type ChannelInput struct {
	ChannelID string `json:"channel_id" jsonschema:"Discord channel snowflake"`
}

type MessagesInput struct {
	ChannelID string `json:"channel_id" jsonschema:"Discord channel snowflake"`
	Before    string `json:"before,omitempty" jsonschema:"Return messages older than this Discord message snowflake"`
	Limit     int    `json:"limit,omitempty" jsonschema:"Page size from 1 through 100; defaults to 50"`
}

type MessageInput struct {
	ChannelID string `json:"channel_id" jsonschema:"Discord channel snowflake"`
	MessageID string `json:"message_id" jsonschema:"Discord message snowflake"`
}

type CurrentUserOutput struct {
	User discordapi.User `json:"user"`
}

type GuildsOutput struct {
	Guilds []discordapi.Guild `json:"guilds"`
}

type ChannelsOutput struct {
	Channels []discordapi.Channel `json:"channels"`
}

type DirectMessagesOutput struct {
	DirectMessages []discordapi.Channel `json:"direct_messages"`
}

type ChannelOutput struct {
	Channel discordapi.Channel `json:"channel"`
}

type MessagesOutput struct {
	Messages   []discordapi.Message `json:"messages"`
	NextBefore string               `json:"next_before,omitempty"`
}

type MessageOutput struct {
	Message discordapi.Message `json:"message"`
}

func New(reader discordapi.Reader, version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "discordo-mcp",
		Version: version,
	}, nil)

	mcp.AddTool(server, readTool(
		"discord_get_current_user",
		"Get the Discord user authenticated by DISCORDO_TOKEN.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, CurrentUserOutput, error) {
		user, err := reader.CurrentUser(ctx)
		return nil, CurrentUserOutput{User: user}, err
	})

	mcp.AddTool(server, readTool(
		"discord_list_guilds",
		"List Discord guilds visible to the authenticated user, sorted by name.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, GuildsOutput, error) {
		guilds, err := reader.Guilds(ctx)
		return nil, GuildsOutput{Guilds: guilds}, err
	})

	mcp.AddTool(server, readTool(
		"discord_list_channels",
		"List channels the authenticated user can view in a Discord guild, sorted by position.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, input GuildInput) (*mcp.CallToolResult, ChannelsOutput, error) {
		channels, err := reader.Channels(ctx, input.GuildID)
		return nil, ChannelsOutput{Channels: channels}, err
	})

	mcp.AddTool(server, readTool(
		"discord_list_direct_messages",
		"List direct-message channels, most recently active first.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, DirectMessagesOutput, error) {
		channels, err := reader.DirectMessages(ctx)
		return nil, DirectMessagesOutput{DirectMessages: channels}, err
	})

	mcp.AddTool(server, readTool(
		"discord_get_channel",
		"Get metadata for one Discord guild channel or direct-message channel.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, input ChannelInput) (*mcp.CallToolResult, ChannelOutput, error) {
		channel, err := reader.Channel(ctx, input.ChannelID)
		return nil, ChannelOutput{Channel: channel}, err
	})

	messagesTool := readTool(
		"discord_get_messages",
		"Get a page of messages from a Discord channel, ordered oldest to newest. Use next_before to continue toward older messages.",
	)
	messagesTool.InputSchema = map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"channel_id": map[string]any{
				"type":        "string",
				"description": "Discord channel snowflake",
				"pattern":     "^[1-9][0-9]{0,19}$",
			},
			"before": map[string]any{
				"type":        "string",
				"description": "Return messages older than this Discord message snowflake",
				"pattern":     "^[1-9][0-9]{0,19}$",
			},
			"limit": map[string]any{
				"type":        "integer",
				"description": "Page size from 1 through 100",
				"default":     50,
				"minimum":     1,
				"maximum":     100,
			},
		},
		"required": []string{"channel_id"},
	}
	mcp.AddTool(server, messagesTool, func(ctx context.Context, _ *mcp.CallToolRequest, input MessagesInput) (*mcp.CallToolResult, MessagesOutput, error) {
		if input.Limit == 0 {
			input.Limit = 50
		}
		page, err := reader.Messages(ctx, input.ChannelID, input.Before, input.Limit)
		return nil, MessagesOutput{
			Messages:   page.Messages,
			NextBefore: page.NextBefore,
		}, err
	})

	mcp.AddTool(server, readTool(
		"discord_get_message",
		"Get one Discord message with author, reply context, attachments, embeds, and reactions.",
	), func(ctx context.Context, _ *mcp.CallToolRequest, input MessageInput) (*mcp.CallToolResult, MessageOutput, error) {
		message, err := reader.Message(ctx, input.ChannelID, input.MessageID)
		return nil, MessageOutput{Message: message}, err
	})

	return server
}

func readTool(name, description string) *mcp.Tool {
	destructive := false
	openWorld := true
	return &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: &destructive,
			IdempotentHint:  true,
			OpenWorldHint:   &openWorld,
		},
	}
}
