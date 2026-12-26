# Step 3: what a message may trigger

Builds on: [step 2](2-who-may-talk.md)

New here: the trigger of a room, and Claude Code commands from chat.

In a group, have the agent answer only when it is meant:

```yaml
kind: AgentMatrixRoom
spec:
  trigger: Mention
  mentionWords: ["robot", "assistant"]
```

Now a message reaches the agent when it holds one of the words, replies to the bot or really mentions it. The exact rules are under [trigger](../reference/objects.md#what-reaches-the-agent).

Claude Code acts on some of what it is given: a slash command, `@path` or `@agent-name`, and `!` for a shell command. All three are off. Turn one on only for a room whose senders you would let type into the session:

```yaml
kind: AgentMatrixRoom
spec:
  enableSlashCommands: true
```

`/compact` written in the room is now typed into the living session. See [what each flag does](../reference/prompts.md#what-a-message-can-make-claude-code-do).

Next: [step 4, more tools](4-tools.md).
