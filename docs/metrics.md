# Observability: Logging and Metrics

This document describes the logging and metrics exposed by the api-extension
binary, how to enable them, and the meaning of every custom metric.

## Logging

The binary uses structured logging via
[controller-runtime's zap logger](https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/log/zap).

- Standard zap flags are accepted, e.g. `--zap-log-level=debug` or
  `--zap-devel=true`. The binary defaults to production mode
  (`--zap-devel=false`, JSON output, info level).
- Not every request is logged (that would be too noisy at scale); request
  volume and latency are tracked with the metrics below instead. Errors are
  always logged.
- Loggers are named per component so entries can be filtered:

  | Logger name                | Emitted by                                            |
  | -------------------------- | ----------------------------------------------------- |
  | `setup`                    | startup / shutdown of the manager and API server      |
  | `api-extension.count`      | `counts` list handler                                 |
  | `api-extension.transaction`| `transactionrequests` create handler                  |
  | `api-extension.query`      | `queries` create handler                              |
  | `api-extension.decision`   | `decisionrequests` create handler                     |

- Errors talking to the HariKube backend or the decision maker sidecar are
  logged at error level with the request context (gvk, namespace, prefix,
  endpoint, ...). Response write failures are logged at info level since the
  status code has usually already been sent to the client.

## Metrics endpoint

Metrics are served by the controller-runtime metrics server, configured with
these flags (see `cmd/main.go`):

| Flag                         | Default  | Description                                              |
| ---------------------------- | -------- | -------------------------------------------------------- |
| `--metrics-bind-address`     | `0`      | Bind address, e.g. `:8443` (HTTPS) or `:8080` (HTTP). `0` disables metrics. |
| `--metrics-secure`           | `true`   | Serve metrics over HTTPS with authn/authz filtering.     |
| `--metrics-cert-path`        | `""`     | Directory containing the metrics server certificate.     |
| `--metrics-cert-name`        | `tls.crt`| Metrics server certificate file name.                    |
| `--metrics-cert-key`         | `tls.key`| Metrics server key file name.                            |

When `--metrics-secure=true` (the default) the endpoint is protected by
Kubernetes authentication and authorization; the required RBAC lives under
`config/rbac/`. In addition to the custom metrics below, the endpoint exposes
the standard controller-runtime, Go runtime, and process metrics
(`controller_runtime_*`, `go_*`, `process_*`, `workqueue_*`).

Health probes are served on `--health-probe-bind-address` (default `:8081`)
at `/healthz` and `/readyz`.

## Custom metrics

All custom metrics carry the `api_extension_` prefix and are registered with
the controller-runtime registry (source: `internal/apiserver/metrics.go`).

### Request metrics

#### `api_extension_requests_total`

Counter. Total number of API extension requests.

| Label       | Values                                   |
| ----------- | ---------------------------------------- |
| `kind`      | `count`, `transaction`, `query`, `decision` |
| `operation` | `list` (count), `create` (transaction/query/decision) |
| `result`    | `success` (HTTP 2xx/3xx), `error` (HTTP >= 400) |

#### `api_extension_request_duration_seconds`

Histogram (default Prometheus buckets). End-to-end latency of API extension
handlers, measured from handler entry to response. Same labels as
`api_extension_requests_total`.

#### `api_extension_errors_total`

Counter. Failed requests, with the HTTP status code kept as a label so alerts
can distinguish client errors (4xx) from backend failures (5xx).

| Label       | Values                                        |
| ----------- | --------------------------------------------- |
| `kind`      | `count`, `transaction`, `query`, `decision`   |
| `operation` | `list`, `create`                              |
| `code`      | HTTP status code, e.g. `400`, `403`, `404`, `500`, `502` |

### Backend call metrics

These measure outbound calls to the HariKube backend (etcd) and the decision
maker sidecar, independently of the client-facing request.

#### `api_extension_backend_requests_total`

Counter. Total number of outbound backend calls.

| Label       | Values                                                  |
| ----------- | ------------------------------------------------------- |
| `backend`   | `harikube`, `decision_maker`                            |
| `operation` | `count` (backend count query), `commit` (transaction commit), `put` (query store), `invoke` (decision maker call) |
| `result`    | `success`, `error`                                      |

#### `api_extension_backend_request_duration_seconds`

Histogram (default Prometheus buckets). Latency of outbound backend calls.
Same labels as `api_extension_backend_requests_total`.

## Cardinality policy

The metrics deliberately do **not** carry high-cardinality labels such as
`namespace`, GVK (`group`/`version`/`kind` of the counted resource), or
object names. Those dimensions are unbounded (one series per namespace ×
resource type would explode the series count and Prometheus memory), so the
label sets above are the contract and are stable across releases.

Use the logs for per-namespace/per-resource debugging: every error log
carries the request context (`namespace`, `gvk`, `prefix`, ...) as structured
fields, and the `kind` label on the metrics tells you which handler to look
at. If a per-namespace breakdown is genuinely required, do it via a recording
rule on a bounded label or a separate opt-in metric — never by adding
namespace to these metrics.

## SLOs and alerting

Because the metrics are aggregated across namespaces and resource types,
SLOs must be defined on the handler-level labels (`kind`, `backend`).
Recommended starting SLOs:

| SLO | Target | PromQL |
| --- | ------ | ------ |
| Request availability per endpoint | ≥ 99.9% success over 30d | `1 - sum by (kind) (rate(api_extension_errors_total[30d])) / sum by (kind) (rate(api_extension_requests_total[30d]))` |
| Request latency p99 per endpoint | ≤ 1s | `histogram_quantile(0.99, sum by (kind, le) (rate(api_extension_request_duration_seconds_bucket[5m])))` |
| HariKube backend availability | ≥ 99.9% of backend calls succeed | `1 - sum(rate(api_extension_backend_requests_total{backend="harikube",result="error"}[5m])) / sum(rate(api_extension_backend_requests_total{backend="harikube"}[5m]))` |
| Decision maker availability | ≥ 99.5% (external dependency) | same expression with `backend="decision_maker"` |

Alert on burn rate rather than the raw 30d ratio so incidents page early.
Example multi-window burn-rate alert for request availability:

```yaml
- alert: ApiExtensionHighErrorRate
  expr: |
    (
      sum by (kind) (rate(api_extension_errors_total[1h]))
        / sum by (kind) (rate(api_extension_requests_total[1h])) > 0.01
    ) and (
      sum by (kind) (rate(api_extension_errors_total[5m]))
        / sum by (kind) (rate(api_extension_requests_total[5m])) > 0.01
    )
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "api-extension {{ $labels.kind }} error rate above 1%"
```

Adjust thresholds to the traffic profile; the `code` label on
`api_extension_errors_total` lets you exclude expected client errors
(4xx) from the SLO if only server-side failures should count:

```promql
sum by (kind) (rate(api_extension_errors_total{code=~"5.."}[5m]))
  / sum by (kind) (rate(api_extension_requests_total[5m]))
```

## Example PromQL queries

Request rate and error ratio per endpoint:

```promql
sum by (kind) (rate(api_extension_requests_total[5m]))

sum by (kind) (rate(api_extension_errors_total[5m]))
  / sum by (kind) (rate(api_extension_requests_total[5m]))
```

p99 request latency per endpoint:

```promql
histogram_quantile(0.99,
  sum by (kind, le) (rate(api_extension_request_duration_seconds_bucket[5m])))
```

HariKube backend availability (share of failing backend calls):

```promql
sum(rate(api_extension_backend_requests_total{backend="harikube",result="error"}[5m]))
  / sum(rate(api_extension_backend_requests_total{backend="harikube"}[5m]))
```
