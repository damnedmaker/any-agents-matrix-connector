# Step 1: one room, one agent, a first answer

Builds on: nothing

New here: a connector, a room and the one tool server the agent answers through.

You need:

- any-agents-session-operator installed, with its `AgentAuth` named `claude` in the namespace `sessions`, as in its quickstart. In its values, list `matrix` in `serviceNamespaces`; with its `networkPolicy.enabled`, also admit the connector's pods (label `app.kubernetes.io/name: any-agents-matrix-connector`) in `networkPolicy.apiIngressFrom`.
- A Matrix account for the bot, its access token, and a room without encryption that the bot is invited to (it joins by itself).

The blocks of this page need a cluster and a homeserver, so CI does not run them.

## Install

Save as `values.yaml`, with the API Service of your operator:

```yaml
operator:
  url: http://aaso-any-agents-session-operator-api.any-agents-session-operator.svc.cluster.local:8080
namespaces: [sessions]            # where the objects, their Secrets and the pools are
secrets: [matrix-bot, chat-token] # the only Secrets the connector may read
tools:
  auth:
    token:
      secretFrom: {name: matrix-tools, value: token}
```

Install the CRD chart first, then the connector:

```shell
helm upgrade --install any-agents-matrix-connector-crds oci://ghcr.io/szymonrychu/charts/any-agents-matrix-connector-crds --version 0.6.0 -n matrix --create-namespace
helm upgrade --install any-agents-matrix-connector oci://ghcr.io/szymonrychu/charts/any-agents-matrix-connector --version 0.6.0 -n matrix -f values.yaml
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
    image: ghcr.io/szymonrychu/any-agents-session-wrapper:0.18.0
  mcpServerRefs: [{name: matrix}]
---
apiVersion: any-agents.io/v1alpha1
kind: SessionPool
metadata: {name: chat, namespace: sessions}
spec:
  agentRef: chat
  maxSessions: 1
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

When both show `Accepted: True`, write in the room. The agent answers there. If not, see the [runbook](../runbook.md).

Before others are in that room, read the [limits](../limits.md): everyone in it talks to the agent.

Next: [step 2, who may talk to it](2-who-may-talk.md).
