package discord

import (
	"testing"
	"time"

	arikawadiscord "github.com/ayn2op/arikawa/v3/discord"
)

func TestMapChannelDirectMessageName(t *testing.T) {
	channel := arikawadiscord.Channel{
		ID:   100,
		Type: arikawadiscord.DirectMessage,
		DMRecipients: []arikawadiscord.User{{
			ID:          200,
			Username:    "river",
			DisplayName: "River",
		}},
	}

	got := mapChannel(channel)
	if got.Name != "River" || got.Type != "direct_message" {
		t.Fatalf("mapChannel() = %#v", got)
	}
	if got.URL != "https://discord.com/channels/@me/100" {
		t.Fatalf("mapChannel() URL = %q", got.URL)
	}
}

func TestMapMessageIncludesContext(t *testing.T) {
	created := time.Date(2026, 7, 27, 12, 34, 56, 123000000, time.FixedZone("test", 2*60*60))
	edited := created.Add(time.Minute)
	message := arikawadiscord.Message{
		ID:        300,
		ChannelID: 100,
		GuildID:   400,
		Type:      arikawadiscord.InlinedReplyMessage,
		Author: arikawadiscord.User{
			ID:       200,
			Username: "river",
		},
		Content:         "new message",
		Timestamp:       arikawadiscord.NewTimestamp(created),
		EditedTimestamp: arikawadiscord.NewTimestamp(edited),
		Pinned:          true,
		Reference: &arikawadiscord.MessageReference{
			MessageID: 299,
			ChannelID: 100,
			GuildID:   400,
		},
		ReferencedMessage: &arikawadiscord.Message{
			ID:        299,
			ChannelID: 100,
			GuildID:   400,
			Author: arikawadiscord.User{
				ID:          201,
				Username:    "sky",
				DisplayName: "Sky",
			},
			Content: "earlier context",
		},
		Attachments: []arikawadiscord.Attachment{{
			ID:          500,
			Filename:    "notes.txt",
			Description: "notes",
			ContentType: "text/plain",
			Size:        42,
			URL:         "https://cdn.example/notes.txt",
		}},
		Embeds: []arikawadiscord.Embed{{
			Type:        arikawadiscord.NormalEmbed,
			Title:       "Title",
			Description: "Description",
			Author:      &arikawadiscord.EmbedAuthor{Name: "Author"},
			Footer:      &arikawadiscord.EmbedFooter{Text: "Footer"},
			Fields:      []arikawadiscord.EmbedField{{Name: "Key", Value: "Value", Inline: true}},
		}},
		Reactions: []arikawadiscord.Reaction{{
			Emoji: arikawadiscord.Emoji{Name: "👍"},
			Count: 3,
			Me:    true,
		}},
	}

	got := mapMessage(message)
	if got.Type != "reply" || got.Timestamp != "2026-07-27T10:34:56.123Z" {
		t.Fatalf("mapMessage() type/timestamp = %q/%q", got.Type, got.Timestamp)
	}
	if got.Reply == nil || got.Reply.Author == nil || got.Reply.Author.DisplayName != "Sky" || got.Reply.Content != "earlier context" {
		t.Fatalf("mapMessage() reply = %#v", got.Reply)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].Size != 42 {
		t.Fatalf("mapMessage() attachments = %#v", got.Attachments)
	}
	if len(got.Embeds) != 1 || got.Embeds[0].Fields[0].Value != "Value" {
		t.Fatalf("mapMessage() embeds = %#v", got.Embeds)
	}
	if len(got.Reactions) != 1 || got.Reactions[0].Emoji != "👍" || !got.Reactions[0].Me {
		t.Fatalf("mapMessage() reactions = %#v", got.Reactions)
	}
}

func TestTypeNameFallbacks(t *testing.T) {
	if got := channelTypeName(999); got != "unknown_999" {
		t.Fatalf("channelTypeName() = %q", got)
	}
	if got := messageTypeName(255); got != "unknown_255" {
		t.Fatalf("messageTypeName() = %q", got)
	}
}
