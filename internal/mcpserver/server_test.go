package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	discordapi "github.com/vitorpy/discordo-mcp/internal/discord"
)

type fakeReader struct {
	messageLimit  int
	messageBefore string
	err           error
}

func (f *fakeReader) CurrentUser(context.Context) (discordapi.User, error) {
	return discordapi.User{ID: "1", Username: "river", DisplayName: "River"}, f.err
}

func (f *fakeReader) Guilds(context.Context) ([]discordapi.Guild, error) {
	return []discordapi.Guild{{ID: "2", Name: "Guild"}}, f.err
}

func (f *fakeReader) Channels(context.Context, string) ([]discordapi.Channel, error) {
	return []discordapi.Channel{{ID: "3", GuildID: "2", Type: "guild_text", Name: "general"}}, f.err
}

func (f *fakeReader) DirectMessages(context.Context) ([]discordapi.Channel, error) {
	return []discordapi.Channel{{ID: "4", Type: "direct_message", Name: "Sky"}}, f.err
}

func (f *fakeReader) Channel(context.Context, string) (discordapi.Channel, error) {
	return discordapi.Channel{ID: "3", GuildID: "2", Type: "guild_text", Name: "general"}, f.err
}

func (f *fakeReader) Messages(_ context.Context, _ string, before string, limit int) (discordapi.MessagePage, error) {
	f.messageLimit = limit
	f.messageBefore = before
	return discordapi.MessagePage{
		Messages:   []discordapi.Message{{ID: "5", ChannelID: "3", Type: "default"}},
		NextBefore: "5",
	}, f.err
}

func (f *fakeReader) Message(context.Context, string, string) (discordapi.Message, error) {
	return discordapi.Message{ID: "5", ChannelID: "3", Type: "default"}, f.err
}

func TestServerExposesOnlyReadTools(t *testing.T) {
	reader := &fakeReader{}
	session := connect(t, New(reader, "test"))

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}

	want := []string{
		"discord_get_channel",
		"discord_get_current_user",
		"discord_get_message",
		"discord_get_messages",
		"discord_list_channels",
		"discord_list_direct_messages",
		"discord_list_guilds",
	}
	got := make([]string, 0, len(result.Tools))
	for _, tool := range result.Tools {
		got = append(got, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || !tool.Annotations.IdempotentHint {
			t.Fatalf("tool %s lacks read-only/idempotent annotations: %#v", tool.Name, tool.Annotations)
		}
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			t.Fatalf("tool %s is not explicitly non-destructive", tool.Name)
		}
		if tool.InputSchema == nil || tool.OutputSchema == nil {
			t.Fatalf("tool %s lacks inferred schemas", tool.Name)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("tool names = %v, want %v", got, want)
	}
}

func TestGetMessagesDefaultsAndStructuredOutput(t *testing.T) {
	reader := &fakeReader{}
	session := connect(t, New(reader, "test"))

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "discord_get_messages",
		Arguments: map[string]any{
			"channel_id": "3",
			"before":     "9",
		},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if result.IsError {
		t.Fatalf("CallTool() tool error: %#v", result.Content)
	}
	if reader.messageLimit != 50 || reader.messageBefore != "9" {
		t.Fatalf("reader received limit=%d before=%q", reader.messageLimit, reader.messageBefore)
	}

	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var output MessagesOutput
	if err := json.Unmarshal(encoded, &output); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
	if len(output.Messages) != 1 || output.NextBefore != "5" {
		t.Fatalf("structured output = %#v", output)
	}
}

func TestGetMessagesSchemaRejectsInvalidLimit(t *testing.T) {
	reader := &fakeReader{}
	session := connect(t, New(reader, "test"))

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "discord_get_messages",
		Arguments: map[string]any{
			"channel_id": "3",
			"limit":      101,
		},
	})
	if err != nil {
		t.Fatalf("CallTool() protocol error = %v", err)
	}
	if !result.IsError {
		t.Fatalf("CallTool() result = %#v, want schema error", result)
	}
	if reader.messageLimit != 0 {
		t.Fatalf("reader was called with invalid limit %d", reader.messageLimit)
	}
}

func TestReaderErrorBecomesToolError(t *testing.T) {
	reader := &fakeReader{err: errors.New("Discord session is not ready; retry this tool call")}
	session := connect(t, New(reader, "test"))

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "discord_get_current_user",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("CallTool() protocol error = %v", err)
	}
	if !result.IsError {
		t.Fatalf("CallTool() result = %#v, want tool error", result)
	}
}

func connect(t *testing.T, server *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect() error = %v", err)
	}
	t.Cleanup(func() { serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect() error = %v", err)
	}
	t.Cleanup(func() { clientSession.Close() })
	return clientSession
}
