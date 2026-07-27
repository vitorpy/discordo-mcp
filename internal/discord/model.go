package discord

import "context"

// Reader is the complete read-only Discord surface exposed over MCP.
type Reader interface {
	CurrentUser(context.Context) (User, error)
	Guilds(context.Context) ([]Guild, error)
	Channels(context.Context, string) ([]Channel, error)
	DirectMessages(context.Context) ([]Channel, error)
	Channel(context.Context, string) (Channel, error)
	Messages(context.Context, string, string, int) (MessagePage, error)
	Message(context.Context, string, string) (Message, error)
}

type User struct {
	ID          string `json:"id" jsonschema:"Discord user snowflake"`
	Username    string `json:"username" jsonschema:"Discord username"`
	DisplayName string `json:"display_name" jsonschema:"Display name, falling back to the username"`
	Bot         bool   `json:"bot" jsonschema:"Whether the user is a bot"`
}

type Guild struct {
	ID          string `json:"id" jsonschema:"Discord guild snowflake"`
	Name        string `json:"name" jsonschema:"Guild name"`
	Description string `json:"description,omitempty" jsonschema:"Guild description when available"`
	Owner       bool   `json:"owner" jsonschema:"Whether the authenticated user owns the guild"`
}

type Channel struct {
	ID            string `json:"id" jsonschema:"Discord channel snowflake"`
	GuildID       string `json:"guild_id,omitempty" jsonschema:"Parent guild snowflake; omitted for direct messages"`
	Type          string `json:"type" jsonschema:"Human-readable Discord channel type"`
	Name          string `json:"name" jsonschema:"Channel or direct-message display name"`
	Topic         string `json:"topic,omitempty" jsonschema:"Channel topic when available"`
	ParentID      string `json:"parent_id,omitempty" jsonschema:"Parent category or channel snowflake"`
	Position      int    `json:"position,omitempty" jsonschema:"Guild channel sort position"`
	LastMessageID string `json:"last_message_id,omitempty" jsonschema:"Most recent known message snowflake"`
	NSFW          bool   `json:"nsfw" jsonschema:"Whether Discord marks the channel as age-restricted"`
	URL           string `json:"url" jsonschema:"Discord client URL for the channel"`
	Recipients    []User `json:"recipients,omitempty" jsonschema:"Participants supplied for a direct message"`
}

type Attachment struct {
	ID          string `json:"id" jsonschema:"Discord attachment snowflake"`
	Filename    string `json:"filename" jsonschema:"Original file name"`
	Description string `json:"description,omitempty" jsonschema:"Attachment description"`
	ContentType string `json:"content_type,omitempty" jsonschema:"Media type when supplied by Discord"`
	Size        uint64 `json:"size" jsonschema:"File size in bytes"`
	URL         string `json:"url" jsonschema:"Discord-hosted attachment URL"`
}

type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type Embed struct {
	Type        string       `json:"type,omitempty"`
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	URL         string       `json:"url,omitempty"`
	Author      string       `json:"author,omitempty"`
	Footer      string       `json:"footer,omitempty"`
	Fields      []EmbedField `json:"fields,omitempty"`
}

type Reaction struct {
	Emoji string `json:"emoji" jsonschema:"Unicode emoji or Discord custom emoji notation"`
	Count int    `json:"count" jsonschema:"Total reaction count"`
	Me    bool   `json:"me" jsonschema:"Whether the authenticated user added this reaction"`
}

type Reply struct {
	MessageID string `json:"message_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	GuildID   string `json:"guild_id,omitempty"`
	Author    *User  `json:"author,omitempty"`
	Content   string `json:"content,omitempty"`
}

type Message struct {
	ID              string       `json:"id" jsonschema:"Discord message snowflake"`
	ChannelID       string       `json:"channel_id" jsonschema:"Channel containing the message"`
	GuildID         string       `json:"guild_id,omitempty" jsonschema:"Guild containing the message; omitted for direct messages"`
	Type            string       `json:"type" jsonschema:"Human-readable Discord message type"`
	Author          User         `json:"author"`
	Content         string       `json:"content"`
	Timestamp       string       `json:"timestamp" jsonschema:"RFC3339 message creation timestamp"`
	EditedTimestamp string       `json:"edited_timestamp,omitempty" jsonschema:"RFC3339 edit timestamp"`
	URL             string       `json:"url" jsonschema:"Discord client URL for the message"`
	Pinned          bool         `json:"pinned"`
	Reply           *Reply       `json:"reply,omitempty"`
	Attachments     []Attachment `json:"attachments,omitempty"`
	Embeds          []Embed      `json:"embeds,omitempty"`
	Reactions       []Reaction   `json:"reactions,omitempty"`
}

type MessagePage struct {
	Messages   []Message `json:"messages" jsonschema:"Messages ordered oldest to newest"`
	NextBefore string    `json:"next_before,omitempty" jsonschema:"Pass this as before to request the next older page; presence only indicates that an older page may exist"`
}
