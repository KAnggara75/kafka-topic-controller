# Architecture Decision Records (ADRs)

## ADR-001: Use `KafkaClient` Interface for Kafka Admin Operations

- **Status**: Accepted
- **Date**: 2026-12-25
- **Source**: Codebase evidence ([kafka/client.go](kafka/client.go), [controllers/kafkatopic_controller_test.go](controllers/kafkatopic_controller_test.go))
- **Context**: `confluent-kafka-go/v2` relies on CGO and a live Kafka broker, making controller unit tests difficult without abstraction.
- **Decision**: Define a `KafkaClient` interface (`GetTopic`, `CreateTopic`, `UpdateTopic`, `NeedsUpdate`) and inject mocks in `controllers` unit tests.
- **Consequences**: Controller reconciliation logic is testable without CGO or a running Kafka broker, while keeping production calls routed through `KafkaAdminClient`.

## ADR-002: Skip Empty Broker Config Values & Increase Requeue Intervals

- **Status**: Accepted
- **Date**: 2026-12-25
- **Source**: GitHub issue #12 & PR #13 ([kafka/topic.go](kafka/topic.go), [controllers/kafkatopic_controller.go](controllers/kafkatopic_controller.go))
- **Context**: Production logs showed an infinite `config mismatch` -> `AlterConfigs` -> `topic updated` loop every ~5 seconds when `DescribeConfigs` returned empty values (`""`) for broker configs, alongside repeated replication factor warnings and short requeue intervals (`5s`/`10s`).
- **Decision**: Skip empty values returned by `DescribeConfigs`, check `configRes[0].Error`, collect and log all mismatched keys in sorted order, only log unsupported replication factor warnings when `desired != current`, and increase requeue intervals (`1m` after update, `5m` when in sync).
- **Consequences**: Eliminates unnecessary broker API spam and makes mismatch logs deterministic; trade-off is slightly longer delay before periodic drift detection (`5m`).
