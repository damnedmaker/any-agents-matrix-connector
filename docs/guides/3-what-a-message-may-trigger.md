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

After the messages of steps 1 and 2, `good morning` and then `robot, good morning` move `ignored` from 2 to 3 and `posted` from 1 to 2 (read as in step 1, taken on the local test setup):

![Counters after trigger Mention: the message without a mention word is ignored, the one with it is posted](../images/step-3-counters.svg)

```text
$ curl -s localhost:9090/metrics | grep -E '^amc_(inbound|sends)_total'
amc_inbound_total{connector="sessions/chat",result="ignored"} 3
amc_inbound_total{connector="sessions/chat",result="posted"} 2
amc_sends_total{result="ok",tool="matrix_send"} 1
```

Claude Code acts on some of what it is given: a slash command, `@path` or `@agent-name`, and `!` for a shell command. All three are off. Turn one on only for a room whose senders you would let type into the session:

```yaml
kind: AgentMatrixRoom
spec:
  enableSlashCommands: true
```

`robot /compact` written in the room now types `/compact` into the living session: with `trigger: Mention` it needs the mention. See [what each flag does](../reference/prompts.md#what-a-message-can-make-claude-code-do).

Next: [step 4, more tools](4-tools.md).
