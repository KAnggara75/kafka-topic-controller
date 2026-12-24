# Project TODO & Technical Debt

## 1. Immediate Tasks
_Urgent tasks affecting reliability, security, or immediate execution._
- [ ] Align `k8s.io/apimachinery` / `k8s.io/client-go` versions with `sigs.k8s.io/controller-runtime`: PR #11 bumped `apimachinery` & `client-go` to `v0.38.0` (`structured-merge-diff/v7`), which fails to compile against `controller-runtime v0.25.3` (`structured-merge-diff/v6`). Currently `go.mod` / `go.sum` are modified locally with `v0.38.0`.
- [ ] Replace `panic(...)` calls in [config/kafka_config.go](config/kafka_config.go) with returned errors so transient cert download failures do not crash the controller process.

## 2. Existing Code Annotations (TODO / FIXME)
_Annotations found directly in source code._
- No `TODO`, `FIXME`, `HACK`, `BUG`, or `DEPRECATED` comments found in source files.
- [config/kafka_config.go:125](config/kafka_config.go): `fmt.Printf("[DEBUG] Using SSL CA location for %s: %s\n", ...)`
- [config/kafka_config.go:128](config/kafka_config.go): `fmt.Printf("[DEBUG] No SSL CA location found for %s, using system defaults\n", ...)`

## 3. Technical Debt & Structural Improvements
_Long-term architectural and refactoring initiatives._
- [ ] Add `Status` subresource (`Ready`, `ObservedGeneration`, `LastSyncTime`) to `KafkaTopic` CRD ([api/v1/kafkatopic_types.go](api/v1/kafkatopic_types.go)) and emit Kubernetes Events via `EventRecorder` (tracked in issue #12).
- [ ] Update [README.md](README.md) to match actual codebase: `spec.cluster` (not `spec.clusterUrl`), `api/v1/` (not `api/v1alpha1/`), `install.yaml` / `deploy/base/` (not `config/crd/bases/` or `deploy/install.yaml`), remove nonexistent `make build` / `make manifests` references, and clarify that topic deletion is not yet implemented.
- [ ] Add unit tests for `NeedsUpdate` (empty values, sorted multi-key mismatches, partition increase/decrease) in [kafka/client_test.go](kafka/client_test.go).
- [ ] Configure Prometheus metrics bind address in [main.go](main.go) if observability metrics are required.
- [ ] Add finalizer-based topic deletion lifecycle only if GitOps deletion semantics are desired.
