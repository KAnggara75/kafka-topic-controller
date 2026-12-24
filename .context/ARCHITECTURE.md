# Architecture

## 1. Component Architecture
- **Pattern**: Kubernetes Operator / Controller Pattern (`CONFIRMED` — [main.go](main.go), [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go)).
- **Interface Abstraction**: `KafkaClient` interface decouples controller reconciliation from `confluent-kafka-go/v2` AdminClient (`CONFIRMED` — [kafka/client.go](kafka/client.go)).

```mermaid
graph TD
    K8sAPI["Kubernetes API Server"] -->|Watch KafkaTopic CRs| Mgr["controller-runtime Manager (main.go)"]
    SCC["Remote Config (SCC_URL / AUTH)"] -->|scc2go.GetEnv| Mgr
    Mgr --> Reconciler["KafkaTopicReconciler"]
    Reconciler -->|getKafkaClient(cluster)| Cache["Client Cache (sync.RWMutex)"]
    Cache -->|cache miss| Cfg["config.GetBaseKafkaConfig"]
    Cfg -->|viper lookup| Env["Env / Config"]
    Cfg -->|HTTP(S) CA cert| CertCache["/tmp/kafka + sync.Map"]
    Cache --> Admin["KafkaAdminClient (confluent-kafka-go/v2)"]
    Admin -->|Admin API / CGO librdkafka| Broker["Kafka Brokers"]
```

## 2. Request & Reconcile Lifecycle
1. Startup ([main.go](main.go)): initializes `zap` logger, loads env config via `scc2go.GetEnv(os.Getenv("SCC_URL"), os.Getenv("AUTH"))`, creates `ctrl.Manager` with `healthz`/`readyz` ping checks, registers `KafkaTopicReconciler`.
2. Reconcile ([controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go)):
   - Fetches `KafkaTopic` CR from Kubernetes API. If not found, ignores error and requeues after `10s`.
   - Resolves or creates a cached `KafkaClient` keyed by `topic.Spec.Cluster`. If client creation fails, logs error and requeues after `1m`.
   - Calls `GetTopic(topic.Name)`:
     - On `kafka.ErrNotFound`, calls `CreateTopic` and requeues after `5s`.
     - On other errors, returns error for controller-runtime exponential backoff.
   - Calls `NeedsUpdate(actual, topic.Spec)`:
     - Compares partitions (increase only; decrease is logged and ignored).
     - Compares normalized `desired.Config` against non-empty broker config values; logs all mismatches in sorted key order.
     - If update needed, calls `UpdateTopic` (`AlterConfigs`, `CreatePartitions`, logs unsupported replication factor change only when `desired != current`) and requeues after `1m`.
   - When in sync, requeues after `5m`.

## 3. Concurrency & Resource Management
- **Client Cache**: `KafkaTopicReconciler.clients` is protected by `sync.RWMutex` using double-checked locking ([controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go)).
- **Cert Cache**: `config.certCache` uses `sync.Map` keyed by cert URL, storing local paths under `/tmp/kafka` ([config/kafka_config.go](config/kafka_config.go)).
- **Operation Timeouts**: All Kafka Admin API calls create a `context.WithTimeout(context.Background(), 15*time.Second)` ([kafka/topic.go](kafka/topic.go)). `GetMetadata` calls use a `5000ms` timeout ([kafka/client.go](kafka/client.go), [kafka/topic.go](kafka/topic.go)).

## 4. Error Handling & Fault Tolerance
- Sentinel error `kafka.ErrNotFound` distinguishes missing topics from transient broker failures ([kafka/client.go](kafka/client.go)).
- `CreateTopic` treats `ckafka.ErrTopicAlreadyExists` as idempotent success ([kafka/topic.go](kafka/topic.go)).
- `GetTopic` explicitly checks `configRes[0].Error` and skips empty broker config values (`""`) to avoid infinite `AlterConfigs` loops ([kafka/topic.go](kafka/topic.go)).
- `config.ensureCert` and `GetBaseKafkaConfig` currently `panic` on cert I/O or missing local cert file errors ([config/kafka_config.go](config/kafka_config.go)).

## 5. Observability & Telemetry
- **Logging**: Structured logging via `controller-runtime`'s `zap` logger written to `os.Stdout` with `UseDevMode(true)` ([main.go](main.go)).
- **Health Checks**: `healthz` and `readyz` endpoints use `healthz.Ping` ([main.go](main.go)).
- **Metrics**: `metricsAddr` in [main.go](main.go) is left as zero-value `""` (controller-runtime default disabled/unspecified).
- **CRD Status / Events**: Not yet implemented (`KafkaTopic` has no `Status` subresource, reconciler has no `EventRecorder`).

## 6. Data & Domain Boundaries
- Kubernetes API type: `kafkav1.KafkaTopic` / `KafkaTopicSpec` ([api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go)).
- Internal broker projection: `kafka.TopicInfo` (`Name`, `Partitions`, `Config`) ([kafka/topic.go](kafka/topic.go)).
- `normalizeConfig` lowercases keys and trims whitespace on both broker and desired configs before comparison ([kafka/util.go](kafka/util.go)).
