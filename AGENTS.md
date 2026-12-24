# AGENTS.md

Guidelines and baseline context for AI agents working in `kafka-topic-controller`.

## Project Overview
Declarative Kubernetes controller (`kafka.kanggara.my.id/v1`) for managing Kafka topics across multiple clusters using `controller-runtime` and `confluent-kafka-go/v2` (CGO / `librdkafka`).

## Context Documentation
Read these files in `.context/` before making architectural changes:
- [.context/CODEBASE_MAP.md](.context/CODEBASE_MAP.md) — Module layout, responsibilities, and dependencies.
- [.context/ARCHITECTURE.md](.context/ARCHITECTURE.md) — Component diagram, reconcile lifecycle, concurrency, and error handling.
- [.context/PROJECT_CONTEXT.md](.context/PROJECT_CONTEXT.md) — Purpose, boundaries, glossary, and runtime constraints.
- [.context/DECISIONS.md](.context/DECISIONS.md) — Append-only Architecture Decision Records (ADRs).
- [.context/TODO.md](.context/TODO.md) — Technical debt, known issues, and immediate follow-ups.

## Development & Verification
- Run tests: `go test ./...`
- Build (requires CGO + `librdkafka`): `CGO_ENABLED=1 go build ./...`
- Pre-commit & pre-push hooks in [.pre-commit-config.yaml](.pre-commit-config.yaml) enforce `go-imports`, `go-vet`, `go-mod-tidy`, `go test`, `go build`, `govulncheck`, `staticcheck`, and `gosec`.

## Conventions & Safety
- Use Conventional Commits (`feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`).
- Never revert or modify unrelated local changes (`go.mod` / `go.sum`) without explicit user confirmation.
- Keep `KafkaTopicReconciler` client access thread-safe (`sync.RWMutex`).
- Keep `NeedsUpdate` and config comparisons deterministic and safe against empty broker config values.
