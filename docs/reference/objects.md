# Objects

API group `any-agents.io`, version `v1alpha1`, namespaced. `any-agents-matrix-connector` reads them in the namespaces of the chart value `namespaces`. Status reasons are in the [runbook](../runbook.md#status-reasons).

## AgentMatrixConnector

Short name `amc`. One Matrix account.

| Field | What |
|---|---|
| `homeserverURL` | required; http or https, no query, fragment or user |
| `userID` | required; the user of the access token |
| `accessTokenSecretRef` | required; `name` and `key` of a Secret of the same namespace |
| `bridge.botIDs`, `bridge.selfIDs` | for bridged chats: the users of the bridge itself, and the users it shows the bot as |
| `owners` | exact user ids whose messages the prompts mark as from an owner |
| `startPrompt`, `followupPrompt`, `replyPrompt`, `filePrompt` | [templates](prompts.md), at most 65536 characters |

Status: conditions `Accepted` and `Connected`.

## AgentMatrixRoom

Short name `amr`. One room, whose messages go to one pool. The name has at most 249 characters.

| Field | What |
|---|---|
| `connectorRef` | required; a connector of the same namespace |
| `roomID` | required; starts with `!`, cannot be changed |
| `poolRef` | required; a `SessionPool` of the same namespace with `matrix` in its `spec.triggerKinds` |
| `trigger` | `All` (default) or `Mention` |
| `mentionWords` | with `Mention` only: at most 10 words of 1 to 64 characters; unset, the display names of the bot |
| `allowedSenders` | the only users heard, at least one; unset, everyone |
| `enableSlashCommands`, `enableAtCommands`, `enableExclCommands` | [off by default](prompts.md#what-a-message-can-make-claude-code-do) |
| `startPrompt`, `followupPrompt`, `replyPrompt`, `filePrompt` | win over those of the connector |

Status: condition `Accepted` and `lastEventTime`.

A room has one session while it lives; its key is `matrix/<object name>`. So an object deleted and made again under the same name for another room would be joined by a session that still lives: use another name, or delete that session first. Of two objects with the same `connectorRef` and `roomID`, the older one counts.

A room object added later starts at that moment: older messages do not reach the agent. On the first start the connector goes on after the bot's last read message; from then on it keeps its place in each room itself.

## What reaches the agent

With `trigger: All`, every message of an allowed sender. With `trigger: Mention`, one of:

- a reply to a message of the bot (its user or a `bridge.selfIDs` user);
- a text or caption that holds one of the words as a whole word, case ignored, `@` optional. Polish letters and inflected forms must match exactly;
- a real mention, when `mentionWords` is empty or a display name of the bot holds one of the words. In a reply only a picked name counts, which comes with a link: `m.mentions` can be copied from the quoted message.

A file without a caption counts only as a reply to the bot. Edits and the quote inside a reply do not count.

## Deleting and missing things

The two kinds can be deleted in any order: no finalizer, webhook or hook. A deleted room gets no new messages, and the tools of its living session answer with an error. A missing reference shows as `Accepted: False`; only the rooms concerned stop, and they recover by themselves. A Secret that is not in the chart value `secrets` counts as missing.
