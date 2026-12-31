# Step 1: one room, one agent, a first answer

Builds on: nothing

New here: a connector, a room and the one tool server the agent answers through.

You need:

- any-agents-session-operator 0.26.0 or newer installed, with its `AgentAuth` named `claude` in the namespace `sessions`, as in its quickstart. In its values, list `matrix` in `serviceNamespaces`; with its `networkPolicy.enabled`, also admit the connector's pods (label `app.kubernetes.io/name: any-agents-matrix-connector`) in `networkPolicy.apiIngressFrom`.
- A Matrix account for the bot, its access token, and a room without encryption that the bot is invited to (it joins by itself).

The blocks of this page need a cluster and a homeserver, so CI does not run them.

A message in the room goes to the connector, which hands it to the `SessionPool` of the room. The operator starts a session, and the agent answers with a tool of the connector.

## The bot and the room

Make a user for the bot on your homeserver, for example `@bot:example.com`, and log it in once for the connector. Write `login.json`:

```json
{"type": "m.login.password",
 "identifier": {"type": "m.id.user", "user": "bot"},
 "password": "<password of the bot>",
 "device_id": "CONNECTOR"}
```

```shell
curl -sS https://matrix.example.com/_matrix/client/v3/login -d @login.json
rm login.json
```

The `access_token` of the answer is the token the connector needs. Do not log that device out: its token ends with it. A homeserver without password login gives tokens in its own way.

Then, as yourself, make a room with encryption off (it cannot be switched off again), invite the bot, and note the room's internal id, which starts with `!`. Matrix clients show it in the room settings.

## Install

Save as `values.yaml`, with the address of your operator's API Service:

```yaml
operator:
  url: http://<operator>-api.<namespace>.svc.cluster.local:8080
namespaces: [sessions]            # where the objects, their Secrets and the pools are
secrets: [matrix-bot, chat-token] # the only Secrets the connector may read
tools:
  auth:
    token:
      secretFrom: {name: matrix-tools, value: token}
```

Install the CRD chart first, then the connector:

```shell
helm upgrade --install any-agents-matrix-connector-crds oci://ghcr.io/damnedmaker/charts/any-agents-matrix-connector-crds --version 0.9.0 -n matrix --create-namespace
helm upgrade --install any-agents-matrix-connector oci://ghcr.io/damnedmaker/charts/any-agents-matrix-connector --version 0.9.0 -n matrix -f values.yaml
```

## The objects

Save as `first-room.yaml` and change the homeserver, the user id and the room id. `chat-token` in `values.yaml` is the Secret the operator makes for the pool `chat`.

```yaml
apiVersion: any-agents.io/v1alpha1
kind: AgentMatrixConnector
metadata: {name: chat, namespace: sessions}
spec:
  homeserverURL: https://matrix.example.com
  userID: "@bot:example.com"
  accessTokenSecretRef: {name: matrix-bot, key: token}
---
apiVersion: any-agents.io/v1alpha1
kind: AgentMatrixRoom
metadata: {name: first, namespace: sessions}
spec:
  connectorRef: chat
  roomID: "!abc:example.com"
  poolRef: chat
---
apiVersion: any-agents.io/v1alpha1
kind: AgentMcpServer
metadata: {name: matrix, namespace: sessions}
spec:
  url: http://any-agents-matrix-connector.matrix.svc.cluster.local:8080/mcp
  auth:
    token:
      secretRef: {name: matrix-tools, key: token}
  sessionHeaders: true # tells the connector which session calls; without it no tool works
---
apiVersion: any-agents.io/v1alpha1
kind: Agent
metadata: {name: chat, namespace: sessions}
spec:
  authRef: claude
  harness:
    image: ghcr.io/damnedmaker/any-agents-session-wrapper:0.24.1
  mcpServerRefs: [{name: matrix}]
---
apiVersion: any-agents.io/v1alpha1
kind: SessionPool
metadata: {name: chat, namespace: sessions}
spec:
  agentRef: chat
  maxSessions: 1
  triggerKinds: [matrix] # without it the operator refuses every message of the connector
```

## First answer

The token of the tools is one random text, stored where the connector runs and where the Agent is. Run the commands one at a time. The third waits for the bot's access token: paste it without a newline, then press Ctrl-D twice.

```sh
TOOLS_TOKEN=$(openssl rand -hex 32)
for ns in matrix sessions; do printf %s "$TOOLS_TOKEN" | kubectl -n "$ns" create secret generic matrix-tools --from-file=token=/dev/stdin; done
kubectl -n sessions create secret generic matrix-bot --from-file=token=/dev/stdin
kubectl apply -f first-room.yaml
kubectl -n sessions get amc,amr
```

The last command shows, once the connector has read the objects and joined the room:

![kubectl get of the connector and the room, both accepted, the connector connected](../images/step-1-objects.svg)

```text
$ kubectl -n sessions get amc,amr
NAME                                      ACCEPTED   CONNECTED   AGE
agentmatrixconnector.any-agents.io/chat   True       True        0s

NAME                                  ACCEPTED   POOL   AGE
agentmatrixroom.any-agents.io/first   True       chat   0s
```

Now write in the room. Messages sent before the room object was made do not reach the agent. The first answer takes as long as the operator needs to start a session.

The connector logs nothing for a message that goes through. Its counters show it. In a second terminal run `kubectl -n matrix port-forward deploy/any-agents-matrix-connector 9090`, then:

![Counters after one message: posted 1, ignored 1, one send that was ok](../images/step-1-counters.svg)

```text
$ curl -s localhost:9090/metrics | grep -E '^amc_(inbound|sends)_total'
amc_inbound_total{connector="sessions/chat",result="ignored"} 1
amc_inbound_total{connector="sessions/chat",result="posted"} 1
amc_sends_total{result="ok",tool="matrix_send"} 1
```

`posted` is your message handed to the pool, `matrix_send` the answer. `ignored` is that same answer coming back: the bot does not hear itself. Both pictures come from the connector run on a local test API server with a fake homeserver and a fake operator (`mise run capture`), so yours differ in ages and counts.

No answer:

- an object is not `Accepted` or not `Connected`: look up its [status reason](../runbook.md#status-reasons);
- `posted` stays 0: the message is older than the room object, or was written in a room other than `roomID`;
- `posted` counts but nothing is sent: look at the session in the operator. The agent answers only through the tools, so check the `AgentMcpServer` and its `sessionHeaders`.

Before others are in that room, read the [limits](../limits.md): everyone in it talks to the agent.

Next: [step 2, who may talk to it](2-who-may-talk.md).
