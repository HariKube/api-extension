# api-extension

This repository contains a Kubernetes API extension to implement advanced data management.

By default it runs as an Aggregation API registered in Kubernetes API, but setting `--apiserver-port=-1` extension became a sidecar next to your application over unix socket `/tmp/api-extension.socket`.

> Recommended CLI: install the [`kubectl-harikube` plugin](https://github.com/HariKube/krew-harikube) so you can use `kubectl harikube ...` instead of building raw aggregation API paths manually.

## Endpoints

> Examples below use native `kubectl create -f -` for the primary format, which works directly with the Kubernetes API. For custom client implementations that need direct HTTP access, the `kubectl --raw` API equivalent is shown as an alternative.

### Count

> HariKube - OpenSource: release-0.15.0 Enterprise: release-0.15.0

Returns the number of resources that match standard Kubernetes selectors without requiring the client to list and count objects manually. This is useful for quotas, reconciliation guards, dashboards, and application-level business rules.

```bash
# Plugin examples
# Cluster scope resource
kubectl harikube get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer
kubectl harikube get counts --field-selector=apiVersion=cert-manager.io/v1,kind=ClusterIssuer

# Namespace scope resource
kubectl harikube get counts -A --field-selector=apiVersion=cert-manager.io,kind=Issuer
kubectl harikube get counts --namespace default --field-selector=apiVersion=cert-manager.io,kind=Issuer

# Label selector
kubectl harikube get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer --selector=key=value

# Field selector
kubectl harikube get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer,.spec.field=value

# Full name call
kubectl harikube get counts.apiserver.api-extension.harikube.info --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer

# Get count only
kubectl harikube get counts --field-selector=apiVersion=cert-manager.io/v1,kind=Issuer -o jsonpath='{.items[0].spec.count}'

# Native aggregated API examples
kubectl get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer
kubectl get counts --field-selector=apiVersion=cert-manager.io/v1,kind=ClusterIssuer
kubectl get counts -A --field-selector=apiVersion=cert-manager.io,kind=Issuer
kubectl get counts --namespace default --field-selector=apiVersion=cert-manager.io,kind=Issuer
kubectl get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer --selector=key=value
kubectl get counts --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer,.spec.field=value
kubectl get counts.apiserver.api-extension.harikube.info --field-selector=apiVersion=cert-manager.io,kind=ClusterIssuer
kubectl get counts --field-selector=apiVersion=cert-manager.io/v1,kind=Issuer -o jsonpath='{.items[0].spec.count}'

# Raw client-style calls
kubectl get --raw "/apis/apiserver.api-extension.harikube.info/v1/counts?fieldSelector=apiVersion=cert-manager.io,kind=ClusterIssuer&labelSelector=key=value"
kubectl get --raw "/apis/apiserver.api-extension.harikube.info/v1/namespaces/default/counts?fieldSelector=apiVersion=cert-manager.io,kind=Issuer&labelSelector=key=value"
```

### Transaction

> HariKube - OpenSource: dev-v0.16.4-0 Enterprise: -

Executes multiple resource mutations as a single logical unit so applications can coordinate related creates, updates, and deletes together. This gives Kubernetes-backed workloads a safer primitive for multi-object state changes such as payments, provisioning, and workflow transitions.

```bash
kubectl create -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: TransactionRequest
metadata:
  name: make-payment-XXX
spec:
  create:
  - apiVersion: v1
    kind: ConfigMap
    metadata:
      name: user-payment-AAA
  update:
  - apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-AAA
      resourceVersion: "6"
  - apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-BBB
      resourceVersion: "2"
  delete:
  - apiVersion: v1
    kind: Secret
    metadata:
      name: token-BBB
      resourceVersion: "9"
EOF
```

#### Custom client using --raw API

```bash
kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/transactionrequests" -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: TransactionRequest
metadata:
  name: make-payment-XXX
spec:
  create:
  - apiVersion: v1
    kind: ConfigMap
    metadata:
      name: user-payment-AAA
  update:
  - apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-AAA
      resourceVersion: "6"
  - apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-BBB
      resourceVersion: "2"
  delete:
  - apiVersion: v1
    kind: Secret
    metadata:
      name: token-BBB
      resourceVersion: "9"
EOF
```

### Decision

> HariKube - OpenSource: release-0.15.0 Enterprise: release-0.15.0

Runs a Laya-compatible `systemOne` decision request through a colocated sidecar and returns the model answers as a Kubernetes-style response object. This is useful for ticket routing, urgency scoring, fraud/risk checks, and other low-latency application decisions that can be expressed as structured state plus typed questions.

```bash
kubectl create -f - -o json <<'EOF'
apiVersion: apiserver.api-extension.harikube.info/v1
kind: DecisionRequest
metadata:
  name: refund-triage
  namespace: default
spec:
  state:
    subject: Refund not received
    body: I cancelled two weeks ago and still have no refund.
  questions:
    department:
      type: choice
      instructions: Which team should handle this ticket?
      criteria:
        billing: payments refunds invoices disputes
        support: product help and bugs
        sales: new purchases
    urgency:
      type: score
      instructions: How urgent is this ticket?
      criteria:
      - not urgent
      - somewhat urgent
      - urgent
      - critical
    churn_risk:
      type: noul
      instructions: Is the customer likely to cancel or dispute?
EOF
```

#### Custom client using --raw API

```bash
kubectl create --raw "/apis/apiserver.api-extension.harikube.info/v1/namespaces/default/decisionrequests" -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info/v1
kind: DecisionRequest
metadata:
  name: refund-triage
  namespace: default
spec:
  state:
    subject: Refund not received
    body: I cancelled two weeks ago and still have no refund.
  questions:
    department:
      type: choice
      instructions: Which team should handle this ticket?
      criteria:
        billing: payments refunds invoices disputes
        support: product help and bugs
        sales: new purchases
    urgency:
      type: score
      instructions: How urgent is this ticket?
      criteria:
      - not urgent
      - somewhat urgent
      - urgent
      - critical
    churn_risk:
      type: noul
      instructions: Is the customer likely to cancel or dispute?
EOF
```

Example response shape:

```json
{
  "apiVersion": "apiserver.api-extension.harikube.info/v1",
  "kind": "DecisionResponse",
  "metadata": {
    "name": "refund-triage",
    "namespace": "default"
  },
  "spec": {
    "answers": {
      "department": {
        "choice": "billing",
        "probabilities": {
          "billing": 0.9415,
          "support": 0.031,
          "sales": 0.0275
        }
      },
      "urgency": {
        "score": 1.3886,
        "distribution": [0.1, 0.2, 0.5, 0.2]
      },
      "churn_risk": {
        "noul": 0.0988
      }
    },
    "usage": {
      "input_tokens": 267
    }
  }
}
```

#### Defaulting webhook example

The recommended implementation is an external Go admission-webhook flow that uses the Kubernetes Go client (the dynamic client is fine) to create a DecisionRequest (apiserver.api-extension.harikube.info/v1) whose spec contains the object's source in spec.state and a question (e.g. contains_sensitive_info) in spec.questions, then examines the DecisionResponse (spec.answers) for the contains_sensitive_info result and emits a JSONPatch to add/set the harikube.io/source-contains-sensitive-info label on the admitted object.

See the standalone, runnable Go sample for a complete implementation at config/samples/defaulting-webhook-sensitive-source.go.

Compact sketch:

```go
// create DecisionRequest via dynamic/typed client, wait or re-fetch DecisionRequest
// inspect resp.Spec.Answers["contains_sensitive_info"]
// if sensitive -> return AdmissionResponse with JSONPatch:
// [{"op":"add","path":"/metadata/labels/harikube.io~1source-contains-sensitive-info","value":"true"}]
```

#### Validation webhook example

The validation flow is an external Go admission-webhook consumer of this API extension that creates a DecisionRequest (apiserver.api-extension.harikube.info/v1) with the object's textual source in spec.state and a question such as contains_sensitive_info in spec.questions, then polls or re-fetches the DecisionRequest to inspect spec.answers["contains_sensitive_info"] and returns an AdmissionReview response that denies the admission (allowed=false) when the answer indicates sensitive content. See the runnable sample at config/samples/validation-webhook-sensitive-source.go for a complete example.

Compact sketch:

```go
// create DecisionRequest, wait/poll for status, check resp.Spec.Answers["contains_sensitive_info"]
// build AdmissionResponse: allowed := (contains_sensitive_info == false)
// if !allowed -> include a rejection message; otherwise allow
```

### Decision sidecar deployment

The default manifests now deploy a `decision-maker` sidecar in the same pod as the aggregated API server. The manager forwards `DecisionRequest` payloads to the sidecar over `http://127.0.0.1:8088/system-one`.

By default the sidecar runs in `mock` mode so integration tests and local clusters do not need to download the real Laya model. The sidecar configuration lives in `config/config/decision-maker.yaml`:

- `url`: endpoint passed into the manager via `--decision-maker-url`
- `provider`: `mock` or `laya`
- `port`: sidecar listen port
- `laya-cache`: cache directory for model assets
- `server.mjs`: the Node.js HTTP wrapper that exposes `/healthz` and `/system-one`

The Laya cache is mounted from a PersistentVolumeClaim so model downloads survive pod restarts and rollouts. The default claim manifest is `config/config/decision-maker-cache-pvc.yaml`, which creates `api-extension-decision-maker-cache` with `ReadWriteOnce` and a `10Gi` request. Adjust the PVC spec if you need a specific `storageClassName`, larger capacity, or different access mode for your cluster.

To switch to the real Laya runtime, set `provider: laya` and optionally create the `api-extension-decision-maker-secrets` secret with `hf-token` when pulling model assets from a private or rate-limited Hugging Face repository.

## Observability

Logging and metrics (Prometheus) are documented in [docs/metrics.md](docs/metrics.md).

## Future Endpoints

Proposed endpoints should follow the same Kubernetes-friendly pattern: standard selectors can stay in native request fields when possible, and any non-standard input should be encapsulated in a request resource instead of custom CLI flags. For read-oriented APIs, a shared request shape is recommended so the same endpoint family can combine Kubernetes-native selectors, Kiine-specific expressions, pagination, ordering, projection, and grouping in a predictable way.

### Exists

Checks whether at least one object matches the target criteria, allowing clients to make fast presence checks without fetching full lists. This is useful for idempotency checks, conditional flows, and readiness logic.

```bash
kubectl create -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: ExistsRequest
metadata:
  name: wallet-AAA
spec:
  resource:
    apiVersion: v1
    kind: Secret
    namespace: default
  filters:
    names:
    - wallet-AAA
    labelSelector:
      matchLabels:
        app: payments
EOF

# Check the result
kubectl get existsrequests wallet-AAA -n default -o jsonpath='{.status.exists}'
```

#### Custom client using --raw API

```bash
kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/existsrequests" -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: ExistsRequest
metadata:
  name: wallet-AAA
spec:
  resource:
    apiVersion: v1
    kind: Secret
    namespace: default
  filters:
    names:
    - wallet-AAA
    labelSelector:
      matchLabels:
        app: payments
EOF
```

### Query

Provides a general read API for application-style lookups over Kubernetes resources. It should be the main endpoint for combining native label selectors, native field selectors, Kiine-specific expressions, projection, ordering, pagination, grouping, count-style queries, distinct queries, and future query operators in a single structured request.

```bash
kubectl create -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: QueryRequest
metadata:
  name: running-api-pods
spec:
  resource:
    apiVersion: v1
    kind: Pod
    namespace: default
  filters:
    objectSelect:
    - expression: ABS(LENGTH(value) - LENGTH(prevValue)) AS diff
    objectWhere:
    - expression: uid != ?
      params:
      - f47ac10b-58cc-4372-a567-0e02b2c3d479
    label:
    - expression: key NOT LIKE '%?%'
      params:
      - foo
    fieldSelector:
    - expression: metadata.name = ?
      params:
      - buzz
#  distinct: ''
#  groupBy: ''
  orderBy: 'createRevision DESC'
  limit: 50
  offset: 0
  having: diff > 10
EOF
```

#### Custom client using --raw API

```bash
kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/queryrequests" -f - <<'EOF'
apiVersion: apiserver.api-extension.harikube.info
kind: QueryRequest
metadata:
  name: running-api-pods
spec:
  resource:
    apiVersion: v1
    kind: Pod
    namespace: default
  filters:
    objectSelect:
    - expression: ABS(LENGTH(value) - LENGTH(prevValue)) AS diff
    objectWhere:
    - expression: uid != ?
      params:
      - f47ac10b-58cc-4372-a567-0e02b2c3d479
    label:
    - expression: key NOT LIKE '%?%'
      params:
      - foo
    fieldSelector:
    - expression: metadata.name = ?
      params:
      - buzz
#  distinct: ''
#  groupBy: ''
  orderBy: 'createRevision DESC'
  limit: 50
  offset: 0
  having: diff > 10
EOF
```

### Aggregates

Computes database-style aggregate functions such as `sum`, `min`, `max`, `avg`, and grouped counts over Kubernetes resources. This helps applications build metrics, quotas, reporting, and reconciliation decisions directly from cluster data.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/billing/aggregaterequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: AggregateRequest
metadata:
  name: deployment-ready-replicas
spec:
  resource:
    apiVersion: apps/v1
    kind: Deployment
    namespace: billing
  filters:
    labelSelector:
      matchLabels:
        team: payments
  aggregate:
    op: sum
    path: .status.readyReplicas
EOF

# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/aggregaterequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: AggregateRequest
metadata:
  name: pods-per-node
spec:
  resource:
    apiVersion: v1
    kind: Pod
  aggregate:
    op: count
    groupBy:
    - .spec.nodeName
EOF
```

### Text Search

Provides full-text indexing and search over projected Kubernetes resource fields such as titles, descriptions, annotations, and tags. Following the aggregation-layer pattern from the microservice blog post, the API server can maintain a dedicated metadata index, return scored matches plus highlights, and optionally feed the matched object references back into `Query` for richer structured filtering.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/textsearchrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: TextSearchRequest
metadata:
  name: tasks-about-payments
spec:
  resource:
    apiVersion: stable.harikube.info/v1
    kind: Task
    namespace: default
  index:
    analyzer: standard
    fields:
    - path: .metadata.name
      weight: 2
    - path: .spec.title
      weight: 5
    - path: .spec.description
      weight: 3
    - path: .spec.tags[*]
      weight: 2
  search:
    query: '"payment retry" OR invoice'
    defaultOperator: and
    fuzziness: 1
  project:
  - path: .metadata.uid
  - path: .metadata.name
  - path: .spec.title
  - path: .spec.status
  limit: 20
EOF

kubectl harikube get textsearchrequests tasks-about-payments -n default -o jsonpath='{.status.hits[*].object.metadata.name}'
kubectl get textsearchrequests tasks-about-payments -n default -o jsonpath='{.status.hits[*].object.metadata.name}'
```

### Distinct

Returns the unique values for a projected field across matching resources. This is useful for discovering active tenants, regions, labels, node names, or any other deduplicated application dimension stored in Kubernetes objects.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/distinctrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: DistinctRequest
metadata:
  name: pod-node-names
spec:
  resource:
    apiVersion: v1
    kind: Pod
  project:
    path: .spec.nodeName
EOF

# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/billing/distinctrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: DistinctRequest
metadata:
  name: deployment-app-labels
spec:
  resource:
    apiVersion: apps/v1
    kind: Deployment
    namespace: billing
  project:
    path: .metadata.labels.app
EOF
```

### Get By UID

Fetches a resource directly by Kubernetes UID, which is useful for event correlation, idempotency records, audit trails, and application workflows that store stable object identity rather than mutable names.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/uidrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: UIDRequest
metadata:
  name: pod-by-uid
spec:
  resource:
    apiVersion: v1
    kind: Pod
    namespace: default
  uid: f47ac10b-58cc-4372-a567-0e02b2c3d479
EOF
```

### Owned Resources

Returns all resources owned by a given parent object using Kubernetes `ownerReferences`. This is useful for garbage-collection analysis, topology inspection, debugging controllers, and application workflows that need to enumerate everything created under one logical owner.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/ownedrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: OwnedRequest
metadata:
  name: deployment-owned-resources
spec:
  owner:
    apiVersion: apps/v1
    kind: Deployment
    namespace: default
    name: user-service
  options:
    recursive: true
EOF
```

### Find By Owners

Finds resources whose `ownerReferences` match one or more owners, making ownership a first-class query primitive. This is useful when applications want to search dependents by owner UID, owner kind, or owner name across namespaces and resource types.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/findbyownerrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: FindByOwnerRequest
metadata:
  name: secrets-owned-by-user-service
spec:
  resource:
    apiVersion: v1
    kind: Secret
  owners:
  - apiVersion: apps/v1
    kind: Deployment
    namespace: default
    name: user-service
  - apiVersion: batch/v1
    kind: Job
    namespace: default
    name: payment-sync
  match:
    mode: any
EOF
```

### Upsert

Creates a resource when it does not exist and updates it when it already exists, giving clients a single idempotent write primitive. This is useful for profiles, ledgers, checkpoints, and any application state that should converge without separate read-before-write logic.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/upsertrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: UpsertRequest
metadata:
  name: wallet-AAA
spec:
  match:
    apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-AAA
  create:
    stringData:
      balance: "100"
  update:
    stringData:
      balance: "150"
EOF
```

### Compare And Set

Applies an update only when the target resource still matches an expected value, providing optimistic concurrency control for application data. This helps prevent lost updates and is especially useful for balances, state machines, counters, and workflow transitions.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/compareandsetrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: CompareAndSetRequest
metadata:
  name: wallet-AAA-balance
spec:
  target:
    apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-AAA
      resourceVersion: "6"
  condition:
    path: .data.balance
    equals: "MTAw"
  patch:
    stringData:
      balance: "150"
EOF
```

### Batch

Executes multiple operations in one request to reduce round trips and coordinate bulk changes. Compared with `Transaction`, this endpoint is better positioned as a throughput-oriented primitive for bulk processing, onboarding, cleanup, and maintenance tasks.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/batchrequests" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: BatchRequest
metadata:
  name: onboarding-AAA
spec:
  batchSize: 10
  create:
  - apiVersion: v1
    kind: ConfigMap
    metadata:
      name: profile-AAA
  - apiVersion: v1
    kind: Secret
    metadata:
      name: wallet-AAA
  delete:
  - apiVersion: v1
    kind: Secret
    metadata:
      name: invitation-token-AAA
EOF
```

### Reservations

Reserves a unique logical key with optional expiration so distributed applications can safely claim identifiers before committing a larger workflow. This is useful for usernames, invoice numbers, seat allocation, idempotency keys, and short-lived locks.

```bash
# Plugin form
cat <<EOF | kubectl harikube create -f -
# Raw API equivalent for custom clients:
# cat <<EOF | kubectl create --raw "/apis/apiserver.api-extension.harikube.info/namespaces/default/reservations" -f -
apiVersion: apiserver.api-extension.harikube.info
kind: Reservation
metadata:
  name: username-john
spec:
  key: usernames/john
  owner:
    apiVersion: apps/v1
    kind: Deployment
    name: user-service
  ttlSeconds: 300
EOF
```
