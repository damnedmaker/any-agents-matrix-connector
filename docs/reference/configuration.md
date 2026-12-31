# Configuration

## Chart values

All are in [values.yaml](../../charts/any-agents-matrix-connector/values.yaml).

| Value | What |
|---|---|
| `operator.url` | required; the API Service of the operator |
| `namespaces` | required; where the objects, their Secrets and the pools live. They must exist |
| `secrets` | required; the only Secrets the connector may read: the bot token of each connector and `<pool>-token` of each pool |
| `tools.auth.token.value` or `.secretFrom.name` and `.secretFrom.value` | required, one of them; a text the chart makes a Secret of, or an existing Secret of the release namespace and the key in it |
| `tools.port`, `files.port` | 8080 and 8081 |
| `clusterDomain` | `cluster.local` |
| `networkPolicy.enabled` | off; ingress only |
| `networkPolicy.gatewayFrom` | required when enabled: the pods of the operator's MCP gateway |
| `networkPolicy.metricsFrom` | who may read port 9090 |
| `image.repository`, `.tag`, `.digest`, `.pullPolicy`, `imagePullSecrets` | the image; an empty tag is the chart's version |
| `commonLabels`, `nodeSelector`, `resources` | passed on |

A `gatewayFrom` for the operator's gateway:

```yaml
networkPolicy:
  enabled: true
  gatewayFrom:
    - namespaceSelector:
        matchLabels: {kubernetes.io/metadata.name: any-agents-session-operator}
      podSelector:
        matchLabels:
          app.kubernetes.io/name: any-agents-session-operator
          app.kubernetes.io/component: mcp-gateway
```

## Ports

| Port | What | With `networkPolicy.enabled`, open to |
|---|---|---|
| 8080 | MCP tools, `/mcp` | `networkPolicy.gatewayFrom` |
| 8081 | file uploads, `PUT /files/<token>` | session pods of `namespaces` |
| 9090 | `/metrics`, `/healthz`, `/readyz` | `networkPolicy.metricsFrom` |

## Command line

    any-agents-matrix-connector serve     # run the service
    any-agents-matrix-connector version
    any-agents-matrix-connector self-update   # replace the binary with a signed release

`self-update` takes `--check`, `--version X.Y.Z`, `--allow-downgrade` and `--skip-signature`: see [update the binary](../runbook.md#update-the-binary).

A missing or wrong setting ends the process with exit code 78 and a message that names the variable, never its value. A wrong command line exits 2.

## Environment variables

| Variable | Default | What |
|---|---|---|
| `OPERATOR_URL` | required | set by the chart |
| `NAMESPACES` | required | comma separated; set by the chart |
| `TOOLS_TOKEN` | required | set by the chart from a Secret |
| `FILES_URL` | required | base of upload addresses; set by the chart |
| `TOOLS_ADDR`, `FILES_ADDR` | `:8080`, `:8081` | set by the chart |
| `METRICS_ADDR` | `:9090` | the chart has no value for it |
| `LOG_LEVEL` | `INFO` | the chart has no value for it |
| `SHUTDOWN_GRACE` | `20s` | the chart has no value for it |
| `UPDATE_NOTICE` | `true` | look for a newer release on GitHub at most once a day and tell about it on stderr; only release and `go install` builds look, and nothing is sent but the request for the release page; an invalid value counts as `false`. The chart has no value for it |

## Metrics

| Metric | Labels |
|---|---|
| `amc_sync_last_success_timestamp_seconds` | `connector` |
| `amc_inbound_total` | `connector`, `result`: `posted`, `ignored`, `refused`, `unreadable` |
| `amc_sends_total` | `tool`, `result` |

The Go and process metrics are there too.
