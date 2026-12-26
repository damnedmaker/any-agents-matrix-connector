# Prompts

`startPrompt` opens a session, `followupPrompt` is each later message. A reply uses `replyPrompt`, a message with a file `filePrompt`; a reply with a file puts the filled `filePrompt` into `.text` of `replyPrompt`. For the first message of a session the filled reply or file prompt is `.text` of `startPrompt`; later it is sent alone. The room's template wins over the connector's, and both over the built in one.

They are Go templates with these fields, empty where they do not apply:

| Field | What |
|---|---|
| `.room.name`, `.sender.name`, `.eventId` | the room, who wrote, the message |
| `.sender.id`, `.sender.owner` | the user id of who wrote; true when it is in the connector's `owners` (the display name never counts) |
| `.text` | the message, or the caption of a file |
| `.headed` | in `startPrompt`: `.text` is a reply or file that the built in template already headed |
| `.quoted.eventId`, `.quoted.sender.name`, `.quoted.text` | the message replied to, at most 500 characters |
| `.quoted.own`, `.quoted.withheld`, `.quoted.missing` | it is the bot's; its sender is not in `allowedSenders`, so only its id is there; it cannot be read |
| `.file.kind`, `.file.name`, `.file.type`, `.file.openable` | `image`, `file`, `video`, `audio` or `sticker`; false for video and audio |

The function `json` quotes a value as one line. A filled prompt over 256 KiB is not sent.

## The built in templates

They start with `Message of an owner:` or `Message, not from an owner:` and print the text and caption with `json`, so no message can add a line or imitate that start. The built in `startPrompt` passes on a reply or file of the built in `replyPrompt` or `filePrompt`, and puts its own header before that of a template of yours.

A template of your own says nothing about owners unless it uses `.sender.owner`. Once you rely on the mark, every template of your own must start with fixed text or with its own `.sender.owner` statement, never with a field a stranger can write. Commands typed raw (`/` and `!`) carry no mark.

## What a message can make Claude Code do

Each flag of the room is off by default. The filter changes a message only where it would take effect.

| Flag | Off | On |
|---|---|---|
| `enableSlashCommands` | a prompt that starts with a command, like `/compact`, gets a note in place of the `/` | a command (after one mention word in a `Mention` room) is typed as it is into the living session. The operator refuses `/exit`, `/quit`, `/login` and `/logout` |
| `enableAtCommands` | `@path` and `@agent-name` get a `\` in front, so no file is attached and no subagent started | left as typed |
| `enableExclCommands` | nothing is checked: a `!` message goes through the templates | a message that starts with `!` (after one mention word in a `Mention` room) is typed into the living session without a template; `enableAtCommands` still applies |

`!` needs a session operator newer than 0.12.0; with older ones it arrives as text. As the first message of a session, a command goes through `startPrompt` and does not run.

With the built in templates text stands before the message, so a `/` in it changes nothing. The note appears where a template of yours starts with `{{ .text }}` or a name; a `/` that the template itself starts with stays.

The `@` filter catches a word that holds `/`, starts with `~` or `.` or has a common file ending, and `@agent-name` and `@"name (agent)"` (lower case, as in Claude Code). See [limits](../limits.md#what-protects-you-and-what-does-not).
