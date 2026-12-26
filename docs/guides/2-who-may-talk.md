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

After the first message and answer of step 1, one message of someone not in the list raises `ignored` from 1 to 2, and `posted` stays (read as in step 1, taken on the local test setup):

![Counters after a message of a sender who is not allowed: ignored 2, posted 1](../images/step-2-counters.svg)

```text
$ curl -s localhost:9090/metrics | grep -E '^amc_(inbound|sends)_total'
amc_inbound_total{connector="sessions/chat",result="ignored"} 2
amc_inbound_total{connector="sessions/chat",result="posted"} 1
amc_sends_total{result="ok",tool="matrix_send"} 1
```

Next: [step 3, what a message may trigger](3-what-a-message-may-trigger.md).
