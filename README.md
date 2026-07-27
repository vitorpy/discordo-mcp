# discordo-mcp

`discordo-mcp` is a compact, read-only MCP server for navigating Discord from
LLM clients. It is a standalone fork of
[ayn2op/discordo](https://github.com/ayn2op/discordo): the TUI has been removed,
while Discordo's existing normal-user token session and browser-compatible
Discord transport are retained.

> [!IMPORTANT]
> Automated user accounts or self-bots are against Discord's Terms of Service.
> This project is read-only, but it still authenticates as a normal Discord
> user. Use it at your own risk and protect your token.

## Features

- stdio MCP transport
- environment-only authentication through `DISCORDO_TOKEN`
- compact, normalized JSON rather than raw Discord payloads
- guild, channel, direct-message, and message navigation
- paginated message history ordered oldest to newest
- reply context, attachment metadata, text-bearing embeds, and reaction counts
- no send, edit, delete, react, typing, read-state, or attachment-download tools

The MCP server initializes immediately. Discord-backed tool calls wait up to 15
seconds for the gateway session to become ready; if it is still connecting,
the tool returns a retryable error.

## Install

```sh
go install github.com/vitorpy/discordo-mcp/cmd/discordo-mcp@latest
```

Or build from a checkout:

```sh
git clone https://github.com/vitorpy/discordo-mcp
cd discordo-mcp
go build ./cmd/discordo-mcp
```

## Configure an MCP client

`discordo-mcp` communicates on stdout, so configure it as a stdio server and
provide the token only through its environment:

```json
{
  "mcpServers": {
    "discord": {
      "command": "discordo-mcp",
      "env": {
        "DISCORDO_TOKEN": "your-discord-user-token"
      }
    }
  }
}
```

Logs are written to the platform cache directory by default, never stdout.
The optional CLI flags are:

```text
--log-path PATH
--log-level debug|info|warn|error
--version
```

## Tools

| Tool | Result |
| --- | --- |
| `discord_get_current_user` | Authenticated user |
| `discord_list_guilds` | Visible guilds |
| `discord_list_channels` | Viewable channels in one guild |
| `discord_list_direct_messages` | Direct-message channels, newest activity first |
| `discord_get_channel` | Metadata for one channel |
| `discord_get_messages` | One page of normalized messages |
| `discord_get_message` | One normalized message |

`discord_get_messages` accepts `channel_id`, optional `before`, and optional
`limit` (default 50, maximum 100). Results are oldest-to-newest. When
`next_before` is present, pass it as `before` to continue toward older history;
it indicates that another page may exist.

All Discord IDs are JSON strings and all timestamps are RFC3339. Every tool is
annotated read-only and idempotent in MCP metadata.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/discordo-mcp
```

## License

Copyright (C) 2025-present ayn2op and contributors.

This fork remains licensed under the GNU General Public License v3.0
(GPL-3.0). See [LICENSE](LICENSE).
