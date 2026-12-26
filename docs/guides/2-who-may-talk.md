# Step 2: who may talk to it

Builds on: [step 1](1-first-answer.md)

New here: allowed senders and owners.

In step 1 everyone in the room talks to the agent. Name the only users it hears on the room, and the users whose words it should know as an owner's on the connector:

```yaml
kind: AgentMatrixConnector
spec:
  owners: ["@alice:example.com"]
---
kind: AgentMatrixRoom
spec:
  allowedSenders: ["@alice:example.com", "@carol:example.com"]
```

Add the fields to `first-room.yaml` and apply it again. Messages of anyone else are now ignored. A message of Alice reaches the agent as `Message of an owner: ...`, one of Carol as `Message, not from an owner: ...`. Both are [prompt templates](../reference/prompts.md) you can change.

Next: [step 3, what a message may trigger](3-what-a-message-may-trigger.md).
