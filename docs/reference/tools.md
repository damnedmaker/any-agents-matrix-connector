# Tools

The MCP server is `/mcp` on the tools port and needs `Authorization: Bearer <token>`. No tool takes a room: it is the room of the calling session, which the operator's gateway names when `sessionHeaders` is true.

| Tool | Arguments | Notes |
|---|---|---|
| `matrix_send` | `text` (1 to 16000 characters), `replyTo` (event id, optional) | posted in parts above 4000 characters |
| `matrix_send_file` | `name`; `text` (at most 2000 characters) and `replyTo` optional | answers with a command |
| `matrix_react` | `eventId`, `key` (one emoji) | 1 to 16 code points, none ASCII |
| `matrix_attachment` | `eventId` | pictures, PDF, zip (as it is, never unpacked) and text; download at most 25 MiB, delivered at most 5 MiB; a picture over 16 megapixels is also `too_large` |
| `matrix_history` | `limit` (1 to 100, default 50), `before` (event id) | oldest first; texts cut at 4000 characters; senders not allowed are `withheld` |

Per room: 20 calls of `matrix_send` and `matrix_react` together a minute, 60 message parts an hour, 10 attachments in 10 minutes. The same `matrix_send` again within 60 seconds posts nothing twice.

## Sending a file

`matrix_send_file` answers with `curl -sS --fail-with-body -T <file> http://<connector>:8081/files/<token>`; the agent runs it with the path of the file. The address posts one file, once, and ends after 10 minutes. The size limit is the upload limit of the homeserver; above it curl gets 413 with the limit.

Upload errors: `bad_address` (403), `expired` and `room_gone` (410), `length_required` (411), `in_use` (409), `busy` (503, try again), `unreadable_body` (400), `too_large` (413), `matrix_failed` (502).

## Errors of the tools

An error result is JSON `{code, message}`: `unknown_session`, `room_gone`, `unknown_event`, `invalid_text`, `invalid_key`, `invalid_request`, `rate_limited`, `partly_sent` (with `sent` and `parts`), `no_attachment`, `unsupported_type`, `too_large`, `file_unavailable`, `unavailable`, `internal`.
