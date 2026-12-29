# Limits

What the connector does not do, or does only partly.

## Rooms and senders

- Only rooms with an `AgentMatrixRoom` count. Encrypted rooms are not supported.
- Without `allowedSenders` everyone in the room talks to the agent, strangers in a group too.
- Messages of the bot, of its shape on a bridge, of the bridge itself and of senders not in `allowedSenders` are ignored. So are edits and deletions of a message already posted.
- `m.notice` messages are not read, except the one a mautrix bridge sends in place of what it could not pass on, a file for example. The agent gets its text, marked as not passed on; the file itself does not arrive. With `trigger: Mention` such a notice normally wakes nobody, unless it replies to the bot; `matrix_history` shows it.
- A message in a thread carries a fallback reply and is treated as a reply.
- With `trigger: Mention`, a suffix that a bridge adds to a display name is part of the name (list `mentionWords` then), and a word next to a letter does not match, emoji words too.
- A room that catches up after an outage reads at most 500 events back.

## Sessions

- An active room holds a slot of its pool until the session ends, at the latest after the `idleTimeout` of the Agent without work. `maxSessions` of the pool must be at least the number of rooms that are active at once.
- A new session remembers only what is in the room.
- The agent answers only through the tools. Nothing else reaches the room.

## What protects you, and what does not

- The command filters act on what Claude Code is known to act on. With `enableAtCommands` off, a bare file name such as `@Makefile`, a directory without `/`, a file with another ending or an MCP resource without `://` is still attached.
- With `enableExclCommands` off, `!` is not checked. Only the fixed text that a template puts in front keeps it from running, so a template of your own must not start with `{{ .text }}` or another field a stranger can write.
- `/files/<token>` needs no login: who has an upload address can post one file into that room for 10 minutes. The address appears in the history of the run, which the operator opens to its admin token, to the token of the pool and to a login of its MCP server for data. A restart of the connector ends the open addresses.
- Pictures the agent sends keep their metadata, GPS position too.
- `sessionHeaders: true` tells that server the names of your sessions. Set it only for servers that need it.

## Operating it

- It runs as one copy.
- When two connectors use one Matrix account, a room that both answer gets two answers. Deny the room in the other one first.
- A messenger may take smaller files than your homeserver (Messenger: about 25 MB), and Meta may block the Facebook account of the bot and ask for a login.
- Releases are built for Linux only. Version 0.x: upgrades may change objects and settings; read the [changelog](../CHANGELOG.md), and upgrade the CRD chart when it says so.
