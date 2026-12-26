# Step 4: more tools for the agent

Builds on: [step 1](1-first-answer.md)

New here: sending files from the session.

The tool server of step 1 already gives the agent all [five tools](../reference/tools.md). `matrix_send_file` answers with a `curl` command that uploads to the connector, and a session reaches only the hosts its Agent is allowed. Add an egress rule:

```yaml
apiVersion: any-agents.io/v1alpha1
kind: AgentHttpEgress
metadata: {name: matrix-files, namespace: sessions}
spec:
  rules:
    - host: any-agents-matrix-connector.matrix.svc.cluster.local
      port: 8081
      scheme: http
      methods: [PUT]
      paths: ["/files/*"]
```

and name it on the Agent:

```yaml
kind: Agent
spec:
  egressRefs: [matrix-files]
```

Apply both. A session still living from step 1 does not get the rule, because egress is set when a run starts: delete that session first. Then ask in the room for a file. The Agent needs a shell to run the command.

Next: [step 5, a bridged messenger](5-bridged-messenger.md).
