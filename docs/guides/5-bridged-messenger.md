# Step 5: a bridged messenger

Builds on: [step 2](2-who-may-talk.md), [step 3](3-what-a-message-may-trigger.md)

New here: a room that a Matrix bridge made for a chat of another messenger.

The connector speaks only Matrix. A [bridge](https://docs.mau.fi/bridges/) turns a chat of another messenger into a Matrix room, and to the connector that room is like any other. The only example here is Messenger through [mautrix-meta](https://docs.mau.fi/bridges/go/meta/authentication.html). The connector's tests do not run a bridge, and other bridges have not been tried.

You need:

- step 1 working;
- a bridge on your homeserver, installed by its own documentation, with its end-to-bridge encryption off (`encryption.default: false`), and its permissions letting the bot's user log in. Encrypted rooms are not supported, and existing portal rooms are not switched back by changing the setting;
- a messenger account for the bot. Meta may block it and ask for a new login.

## Log the bot in

The bot's Matrix user is the one that logs in to the bridge, so sign in as the bot with a Matrix client, start a chat with the bridge bot (for Messenger usually `@facebookbot:example.com`) and send `login <mode>`, for Messenger `login messenger` or `login facebook` (plain `login` only lists the modes). Follow [the bridge's steps](https://docs.mau.fi/bridges/go/meta/authentication.html). The bridge then invites the bot to a room for each chat it shows. In the client, note the id of the room you want, and the user ids of the people in it.

## The objects

A bridge has users of its own in the room. Tell the connector which they are:

```yaml
kind: AgentMatrixConnector
spec:
  bridge:
    botIDs: ["@facebookbot:example.com"] # the bridge itself
    selfIDs: ["@facebook_1000:example.com"] # the bot as the bridge shows it
```

Messages of both are ignored, so notices of the bridge and the bot's own words do not come back to the agent. A reply to, or a real mention of, a `selfIDs` user counts as one to the bot. Copy the ids from the member list: their shape is set by the bridge's configuration.

Add one room object for each chat that the agent should hear:

```yaml
apiVersion: any-agents.io/v1alpha1
kind: AgentMatrixRoom
metadata: {name: messenger, namespace: sessions}
spec:
  connectorRef: chat
  roomID: "!def:example.com"
  poolRef: chat
  allowedSenders: ["@facebook_2000:example.com"]
```

Raise `maxSessions` of the pool to the number of rooms active at once. Apply, check that the room is `Accepted: True`, and write from the other messenger.

Both rooms are accepted (taken on the local test setup, where a fake homeserver plays the bridge):

![The connector and both rooms accepted, the second one for the messenger chat](../images/step-5-objects.svg)

```text
$ kubectl -n sessions get amc,amr
NAME                                      ACCEPTED   CONNECTED   AGE
agentmatrixconnector.any-agents.io/chat   True       True        7s

NAME                                      ACCEPTED   POOL   AGE
agentmatrixroom.any-agents.io/first       True       chat   7s
agentmatrixroom.any-agents.io/messenger   True       chat   0s
```

`allowedSenders` and `owners` take the ids the bridge gives to people, not their names. Without `allowedSenders` everyone in the chat talks to the agent. In a group, set `trigger: Mention` with `mentionWords`: a bridge may add a suffix to a display name.

The messenger may take smaller files than your homeserver: see [limits](../limits.md#operating-it). A full set of objects is in [the example](../examples/messenger.yaml).
