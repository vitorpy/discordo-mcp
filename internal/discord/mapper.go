package discord

import (
	"fmt"
	"strings"
	"time"

	arikawadiscord "github.com/ayn2op/arikawa/v3/discord"
)

func mapUser(user arikawadiscord.User) User {
	return User{
		ID:          user.ID.String(),
		Username:    user.Username,
		DisplayName: user.DisplayOrUsername(),
		Bot:         user.Bot,
	}
}

func mapGuild(guild arikawadiscord.Guild) Guild {
	return Guild{
		ID:          guild.ID.String(),
		Name:        guild.Name,
		Description: guild.Description,
		Owner:       guild.Owner,
	}
}

func mapChannel(channel arikawadiscord.Channel) Channel {
	recipients := make([]User, 0, len(channel.DMRecipients))
	names := make([]string, 0, len(channel.DMRecipients))
	for _, recipient := range channel.DMRecipients {
		mapped := mapUser(recipient)
		recipients = append(recipients, mapped)
		names = append(names, mapped.DisplayName)
	}

	name := channel.Name
	if name == "" {
		name = strings.Join(names, ", ")
	}
	if name == "" && channel.Type == arikawadiscord.DirectMessage {
		name = "Direct Message"
	} else if name == "" && channel.Type == arikawadiscord.GroupDM {
		name = "Group Direct Message"
	}

	return Channel{
		ID:            channel.ID.String(),
		GuildID:       channel.GuildID.String(),
		Type:          channelTypeName(channel.Type),
		Name:          name,
		Topic:         channel.Topic,
		ParentID:      channel.ParentID.String(),
		Position:      channel.Position,
		LastMessageID: channel.LastMessageID.String(),
		NSFW:          channel.NSFW,
		URL:           channel.URL(),
		Recipients:    recipients,
	}
}

func mapMessage(message arikawadiscord.Message) Message {
	result := Message{
		ID:          message.ID.String(),
		ChannelID:   message.ChannelID.String(),
		GuildID:     message.GuildID.String(),
		Type:        messageTypeName(message.Type),
		Author:      mapUser(message.Author),
		Content:     message.Content,
		Timestamp:   formatTimestamp(message.Timestamp),
		URL:         message.URL(),
		Pinned:      message.Pinned,
		Attachments: make([]Attachment, 0, len(message.Attachments)),
		Embeds:      make([]Embed, 0, len(message.Embeds)),
		Reactions:   make([]Reaction, 0, len(message.Reactions)),
	}
	if message.EditedTimestamp.IsValid() {
		result.EditedTimestamp = formatTimestamp(message.EditedTimestamp)
	}

	for _, attachment := range message.Attachments {
		result.Attachments = append(result.Attachments, Attachment{
			ID:          attachment.ID.String(),
			Filename:    attachment.Filename,
			Description: attachment.Description,
			ContentType: attachment.ContentType,
			Size:        attachment.Size,
			URL:         string(attachment.URL),
		})
	}

	for _, embed := range message.Embeds {
		mapped := Embed{
			Type:        string(embed.Type),
			Title:       embed.Title,
			Description: embed.Description,
			URL:         string(embed.URL),
			Fields:      make([]EmbedField, 0, len(embed.Fields)),
		}
		if embed.Author != nil {
			mapped.Author = embed.Author.Name
		}
		if embed.Footer != nil {
			mapped.Footer = embed.Footer.Text
		}
		for _, field := range embed.Fields {
			mapped.Fields = append(mapped.Fields, EmbedField{
				Name:   field.Name,
				Value:  field.Value,
				Inline: field.Inline,
			})
		}
		result.Embeds = append(result.Embeds, mapped)
	}

	for _, reaction := range message.Reactions {
		result.Reactions = append(result.Reactions, Reaction{
			Emoji: reaction.Emoji.String(),
			Count: reaction.Count,
			Me:    reaction.Me,
		})
	}

	if message.Reference != nil || message.ReferencedMessage != nil {
		result.Reply = &Reply{}
		if message.Reference != nil {
			result.Reply.MessageID = message.Reference.MessageID.String()
			result.Reply.ChannelID = message.Reference.ChannelID.String()
			result.Reply.GuildID = message.Reference.GuildID.String()
		}
		if message.ReferencedMessage != nil {
			author := mapUser(message.ReferencedMessage.Author)
			result.Reply.Author = &author
			result.Reply.Content = message.ReferencedMessage.Content
			if result.Reply.MessageID == "" {
				result.Reply.MessageID = message.ReferencedMessage.ID.String()
			}
			if result.Reply.ChannelID == "" {
				result.Reply.ChannelID = message.ReferencedMessage.ChannelID.String()
			}
			if result.Reply.GuildID == "" {
				result.Reply.GuildID = message.ReferencedMessage.GuildID.String()
			}
		}
	}

	return result
}

func formatTimestamp(timestamp arikawadiscord.Timestamp) string {
	if !timestamp.IsValid() {
		return ""
	}
	return timestamp.Time().UTC().Format(time.RFC3339Nano)
}

func channelTypeName(channelType arikawadiscord.ChannelType) string {
	names := map[arikawadiscord.ChannelType]string{
		arikawadiscord.GuildText:               "guild_text",
		arikawadiscord.DirectMessage:           "direct_message",
		arikawadiscord.GuildVoice:              "guild_voice",
		arikawadiscord.GroupDM:                 "group_direct_message",
		arikawadiscord.GuildCategory:           "guild_category",
		arikawadiscord.GuildAnnouncement:       "guild_announcement",
		arikawadiscord.GuildStore:              "guild_store",
		arikawadiscord.GuildAnnouncementThread: "guild_announcement_thread",
		arikawadiscord.GuildPublicThread:       "guild_public_thread",
		arikawadiscord.GuildPrivateThread:      "guild_private_thread",
		arikawadiscord.GuildStageVoice:         "guild_stage_voice",
		arikawadiscord.GuildDirectory:          "guild_directory",
		arikawadiscord.GuildForum:              "guild_forum",
	}
	if name, ok := names[channelType]; ok {
		return name
	}
	return fmt.Sprintf("unknown_%d", channelType)
}

func messageTypeName(messageType arikawadiscord.MessageType) string {
	names := map[arikawadiscord.MessageType]string{
		arikawadiscord.DefaultMessage:                             "default",
		arikawadiscord.RecipientAddMessage:                        "recipient_add",
		arikawadiscord.RecipientRemoveMessage:                     "recipient_remove",
		arikawadiscord.CallMessage:                                "call",
		arikawadiscord.ChannelNameChangeMessage:                   "channel_name_change",
		arikawadiscord.ChannelIconChangeMessage:                   "channel_icon_change",
		arikawadiscord.ChannelPinnedMessage:                       "channel_pinned_message",
		arikawadiscord.GuildMemberJoinMessage:                     "guild_member_join",
		arikawadiscord.NitroBoostMessage:                          "nitro_boost",
		arikawadiscord.NitroTier1Message:                          "nitro_tier_1",
		arikawadiscord.NitroTier2Message:                          "nitro_tier_2",
		arikawadiscord.NitroTier3Message:                          "nitro_tier_3",
		arikawadiscord.ChannelFollowAddMessage:                    "channel_follow_add",
		arikawadiscord.GuildDiscoveryDisqualifiedMessage:          "guild_discovery_disqualified",
		arikawadiscord.GuildDiscoveryRequalifiedMessage:           "guild_discovery_requalified",
		arikawadiscord.GuildDiscoveryGracePeriodInitialWarning:    "guild_discovery_grace_period_initial_warning",
		arikawadiscord.GuildDiscoveryGracePeriodFinalWarning:      "guild_discovery_grace_period_final_warning",
		arikawadiscord.ThreadCreatedMessage:                       "thread_created",
		arikawadiscord.InlinedReplyMessage:                        "reply",
		arikawadiscord.ChatInputCommandMessage:                    "chat_input_command",
		arikawadiscord.ThreadStarterMessage:                       "thread_starter",
		arikawadiscord.GuildInviteReminderMessage:                 "guild_invite_reminder",
		arikawadiscord.ContextMenuCommand:                         "context_menu_command",
		arikawadiscord.AutoModerationActionMessage:                "auto_moderation_action",
		arikawadiscord.RoleSubscriptionPurchaseMessage:            "role_subscription_purchase",
		arikawadiscord.InteractionPremiumUpsellMessage:            "interaction_premium_upsell",
		arikawadiscord.StageStartMessage:                          "stage_start",
		arikawadiscord.StageEndMessage:                            "stage_end",
		arikawadiscord.StageSpeakerMessage:                        "stage_speaker",
		arikawadiscord.StageTopicMessage:                          "stage_topic",
		arikawadiscord.GuildApplicationPremiumSubscriptionMessage: "guild_application_premium_subscription",
	}
	if name, ok := names[messageType]; ok {
		return name
	}
	return fmt.Sprintf("unknown_%d", messageType)
}
