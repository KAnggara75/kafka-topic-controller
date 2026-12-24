# Codebase Navigation Map

## Repository Root
- **Responsibility**: Application bootstrap, build/runtime packaging, CI/CD, and sample manifests.
- **Entry / Key Files**:
  - [main.go](main.go) — Registers schemes (`clientgoscheme`, `kafkav1`), initializes `zap` logger, loads config via `scc2go.GetEnv(SCC_URL, AUTH)`, builds `ctrl.Manager`, registers `KafkaTopicReconciler`, adds `healthz`/`readyz` probes, and starts manager.
  - [go.mod](go.mod) — Go module `github.com/KAnggara75/kafka-topic-controller` (`go 1.27.0`).
  - [Dockerfile](Dockerfile) — Multi-stage CGO-enabled build (`golang:1.27.5-bookworm` + `librdkafka-dev` -> `debian:bookworm-slim` + `librdkafka1`, runs as non-root `appuser` UID 10001).
  - [install.yaml](install.yaml) — Bundled Kubernetes manifest.
  - [example.yaml](example.yaml) — Example `KafkaTopic` CR manifest.
  - [.pre-commit-config.yaml](.pre-commit-config.yaml) — Local pre-commit and pre-push hooks (`go-imports`, `go-vet`, `go-mod-tidy`, `go test`, `go build`, `govulncheck`, `staticcheck`, `gosec`).
- **Dependencies**: `sigs.k8s.io/controller-runtime`, `k8s.io/apimachinery`, `k8s.io/client-go`, `github.com/confluentinc/confluent-kafka-go/v2`, `github.com/spf13/viper`, `github.com/KAnggara75/scc2go`.
- **Consumers**: Kubernetes cluster runtime (`deploy/base/deployment.yaml`).
- **External Integrations**: Kubernetes API Server, remote config service via `SCC_URL`/`AUTH` (`scc2go`), Kafka brokers.

## `api/v1`
- **Responsibility**: Defines the `KafkaTopic` Custom Resource API schema (`kafka.kanggara.my.id/v1`).
- **Entry / Key Files**:
  - [api/v1/groupversion_info.go](api/v1/groupversion_info.go) — Registers `GroupVersion` (`kafka.kanggara.my.id/v1`) and `AddToScheme`.
  - [api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go) — Defines `KafkaTopicSpec` (`cluster`, `partitions`, `replicationFactor`, `config`), `KafkaTopic`, `KafkaTopicList`, and manual `DeepCopyObject` implementations.
- **Dependencies**: `k8s.io/apimachinery/pkg/apis/meta/v1`, `k8s.io/apimachinery/pkg/runtime`.
- **Consumers**: [main.go](main.go), [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go), [kafka/client.go](kafka/client.go), [kafka/topic.go](kafka/topic.go).
- **Key Notes**: No `Status` subresource is defined yet (`CONFIRMED`).

## `config`
- **Responsibility**: Resolves per-cluster Kafka connection settings and downloads/caches SSL CA certificates.
- **Entry / Key Files**:
  - [config/kafka_config.go](config/kafka_config.go) — `GetBaseKafkaConfig(clusterName)` reads `kafka.<clusterName>.<key>` via `viper` with fallback to `kafka.<key>`; downloads HTTP(S) `ssl.ca.location` certs into `/tmp/kafka` using `os.OpenRoot` and caches paths in `sync.Map`.
- **Dependencies**: `github.com/confluentinc/confluent-kafka-go/v2/kafka`, `github.com/spf13/viper`.
- **Consumers**: [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go).
- **External Integrations**: HTTP(S) cert endpoints (`ssl.ca.location`), local filesystem (`/tmp/kafka`).
- **Key Notes**: Uses `panic(...)` on certificate download/file failures and `fmt.Printf("[DEBUG] ...")` for CA logging (`CONFIRMED`).

## `controllers`
- **Responsibility**: Kubernetes reconciliation loop for `KafkaTopic` resources with thread-safe multi-cluster client caching.
- **Entry / Key Files**:
  - [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go) — `KafkaTopicReconciler` caches `kafka.KafkaClient` per `topic.Spec.Cluster` using `sync.RWMutex` double-checked locking; reconciles create/update against Kafka and requeues (`1m` after update, `5m` when in sync, `5s` after create).
  - [controllers/kafkatopic_controller_test.go](controllers/kafkatopic_controller_test.go) — Unit tests using `MockKafkaClient` and `controller-runtime` fake client for create and update paths.
- **Dependencies**: [api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go), [config/kafka_config.go](config/kafka_config.go), [kafka/client.go](kafka/client.go), `sigs.k8s.io/controller-runtime`.
- **Consumers**: Registered in [main.go](main.go).
- **Key Notes**: No finalizer or topic deletion handling implemented (`CONFIRMED`).

## `kafka`
- **Responsibility**: Kafka AdminClient wrapper implementing topic inspection, creation, update, and config drift detection.
- **Entry / Key Files**:
  - [kafka/client.go](kafka/client.go) — Defines `KafkaClient` interface, `KafkaAdminClient` struct, sentinel `ErrNotFound`, and `NewKafkaAdminClient` (validates connectivity via `GetMetadata` with 5s timeout).
  - [kafka/topic.go](kafka/topic.go) — Implements `GetTopic`, `CreateTopic`, `UpdateTopic` (`AlterConfigs`, `CreatePartitions`, replication factor mismatch warning), and `NeedsUpdate` (collects all config mismatches deterministically).
  - [kafka/util.go](kafka/util.go) — `normalizeConfig` lowercases keys and trims whitespace.
  - [kafka/client_test.go](kafka/client_test.go) — Nil-client guard tests and constructor smoke test.
- **Dependencies**: `github.com/confluentinc/confluent-kafka-go/v2/kafka` (CGO / `librdkafka`), [api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go).
- **Consumers**: [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go).
- **External Integrations**: Kafka broker Admin API (`DescribeTopics`, `DescribeConfigs`, `CreateTopics`, `AlterConfigs`, `CreatePartitions`, `GetMetadata`).

## `deploy/base`
- **Responsibility**: Kustomize base manifests for deploying the controller to Kubernetes.
- **Entry / Key Files**:
  - `deploy/base/crd.yaml`, `deploy/base/deployment.yaml`, `deploy/base/kustomization.yaml`, `deploy/base/namespace.yaml`, `deploy/base/rbac-role.yaml`, `deploy/base/rbac-role-binding.yaml`, `deploy/base/sa.yaml`.
- **Consumers**: Kubernetes / ArgoCD GitOps pipelines (`INFERRED` from [README.md](README.md)).
