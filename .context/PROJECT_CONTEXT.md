# Project Context

## Project Purpose
Declarative Kubernetes controller that manages Kafka topics across one or more Kafka clusters via `KafkaTopic` Custom Resources (`kafka.kanggara.my.id/v1`), designed to fit GitOps workflows (`CONFIRMED` — [README.md](README.md), [api/v1/groupversion_info.go](api/v1/groupversion_info.go)).

## System Boundary
- **In-Scope**: Watching `KafkaTopic` CRs, creating missing topics, updating topic configs, increasing partition counts, caching per-cluster Kafka AdminClients, and downloading/caching SSL CA certificates from URLs.
- **Out-of-Scope / External**: Kafka broker lifecycle, automatic topic deletion (no finalizer), automatic partition decrease, automatic replication factor changes, secret management (delegated to `scc2go` / env vars / K8s secrets).

## Main Actors
- **Platform / Service Developers**: Define `KafkaTopic` manifests in Kubernetes/GitOps.
- **Kubernetes API Server**: Stores `KafkaTopic` CRs and dispatches watch events.
- **Kafka Brokers**: Target clusters receiving Admin API operations.
- **Remote Config Server (`SCC_URL`)**: Supplies runtime configuration via `scc2go`.

## Domain Concepts & Glossary
- **`KafkaTopic`**: Custom Resource (`kafka.kanggara.my.id/v1`) specifying `cluster`, `partitions`, `replicationFactor`, and `config` map.
- **`cluster`**: Logical cluster alias or bootstrap server address used both as the cache key in `KafkaTopicReconciler` and the `viper` lookup prefix (`kafka.<cluster>.*`).
- **`TopicInfo`**: Normalized runtime representation of a topic's actual state from Kafka (`Name`, `Partitions`, `Config`).

## External Systems
- Kubernetes API Server
- Kafka Brokers (SASL/SSL supported via `confluent-kafka-go/v2`)
- Remote config endpoint (`SCC_URL` / `AUTH` via `github.com/KAnggara75/scc2go`)
- HTTP(S) CA certificate endpoints (`ssl.ca.location`)

## Runtime Environment & Constraints
- **Go Version**: `1.27.0` in [go.mod](go.mod); container build uses `golang:1.27.5-bookworm` ([Dockerfile](Dockerfile)).
- **CGO Required**: `CGO_ENABLED=1` with `librdkafka-dev` (build) and `librdkafka1` (runtime) ([Dockerfile](Dockerfile)).
- **Container User**: Non-root `appuser` (UID `10001`), `TZ=Asia/Jakarta`, `PORT=8081`.

## Coding Conventions & Standards
- Conventional Commits (`feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`).
- Pre-commit & pre-push checks configured in [.pre-commit-config.yaml](.pre-commit-config.yaml): `go-imports`, `go-vet`, `go-mod-tidy`, `go test`, `go build`, `govulncheck`, `staticcheck`, `gosec`.

## Known Limitations
- Automatic topic deletion is not implemented (`CONFIRMED` — no finalizer in [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go)).
- Replication factor changes are not automated (`CONFIRMED` — [kafka/topic.go](kafka/topic.go)).
- Partition decreases are not supported (`CONFIRMED` — [kafka/topic.go](kafka/topic.go)).
- `KafkaTopic` CRD lacks a `Status` subresource and Kubernetes Events (`CONFIRMED` — [api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go)).
- Target SLA, max cluster/topic scale, and disaster recovery policy: `UNKNOWN — not established yet.`
