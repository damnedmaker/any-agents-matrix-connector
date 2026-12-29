# any-agents-matrix-connector

Talk to your coding agents from a chat room.

## Why

An agent session on a cluster is reached through an HTTP API, not where people talk. This connector turns a Matrix room into the way in: a message in the room becomes a message for a `SessionPool` of [any-agents-session-operator](https://github.com/damnedmaker/any-agents-session-operator), and the agent answers in that room with a tool. It is one Go process with no database: the messages and its place in them are in Matrix, the queue is in the operator, the settings are custom resources.

```mermaid
flowchart LR
  R["Matrix room"] <--> C["connector"]
  C -->|message| O["session operator"]
  O --> S["agent session, one per room"]
  S -->|tools, through the MCP gateway| C
```

## What you get

- [One session per room](docs/reference/objects.md#agentmatrixroom) while it lives
- [Rules for who is heard](docs/guides/2-who-may-talk.md) and whose words are marked as an owner's
- [Filters for what a message may trigger](docs/guides/3-what-a-message-may-trigger.md): slash, `@` and `!` commands are off
- [Tools for the agent](docs/reference/tools.md): send, send a file, react, read attachments and history
- [Bridged messengers](docs/guides/5-bridged-messenger.md): a chat of a Matrix bridge is a room like any other

## Quick start

You need a cluster with the session operator, a Matrix account for the bot and an unencrypted room. [Step 1](docs/guides/1-first-answer.md) installs the connector and writes `first-room.yaml`. Then run these one at a time; the third waits for the access token of the bot on standard input:

```sh
TOOLS_TOKEN=$(openssl rand -hex 32)
for ns in matrix sessions; do printf %s "$TOOLS_TOKEN" | kubectl -n "$ns" create secret generic matrix-tools --from-file=token=/dev/stdin; done
kubectl -n sessions create secret generic matrix-bot --from-file=token=/dev/stdin
kubectl apply -f first-room.yaml
kubectl -n sessions get amc,amr
```

![The connector and the room after step 1, both accepted](docs/images/step-1-objects.svg)

Write in the room: the agent answers there. Next: [step 2, who may talk to it](docs/guides/2-who-may-talk.md).

## When not to use it

- Your rooms are encrypted: encrypted rooms are not supported.
- Your messenger has no Matrix bridge: the connector speaks only Matrix.
- You need an agent to remember a conversation after its session ended: it can only read the room again.
- You do not run agents with the session operator.

The full list is in [limits](docs/limits.md).

## Documentation

- [The path](docs/README.md): from one room to a bridged messenger
- [Limits](docs/limits.md) and the [runbook](docs/runbook.md)
- Reference: [objects](docs/reference/objects.md), [prompts](docs/reference/prompts.md), [tools](docs/reference/tools.md), [configuration](docs/reference/configuration.md)

## Other any projects

- [any-agents-session-operator](https://github.com/damnedmaker/any-agents-session-operator): Claude Code sessions as Kubernetes objects
- [any-sdd](https://github.com/damnedmaker/any-sdd): specs, decisions and tasks of your agents
- [any-rag](https://github.com/damnedmaker/any-rag): shared document search for agents
- [any-secrets](https://github.com/damnedmaker/any-secrets): agents put passwords into encrypted files without seeing them
- [any-skills](https://github.com/damnedmaker/any-skills): serves skills to agents over MCP

## Development

    mise install
    mise run lint
    mise run test
    mise run check:hygiene

## License

Apache-2.0, see [LICENSE](LICENSE).
