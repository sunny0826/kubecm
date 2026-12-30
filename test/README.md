# Testing Guide

This directory contains the end-to-end testing infrastructure for `kubecm`.

## Test Tiers

### 1. Unit Tests (`cmd/`, `pkg/`)
Fast isolated tests alongside the production code.

```bash
make test
go test -race ./pkg/...
```

### 2. Offline Go E2E Tests (`test/e2e/`)
Black-box tests against the compiled `kubecm` binary with isolated `KUBECONFIG` / `KUBECM_HOME` and structured `clientcmd` kubeconfig assertions. Requires no Docker or Kubernetes cluster.

```bash
make e2e-test
# or directly (TestMain auto-builds kubecm if KUBECM_BIN is unset)
go test -v ./test/e2e/...
# or via runner script
./test/run-e2e.sh -v
```

### 3. Kind Real-Cluster Go E2E Tests (`test/e2e/kind_test.go`, `//go:build kind`)
Validates commands that talk to a live Kubernetes API server (`list` status/summary, `namespace`, `create` CSR/RBAC + `kubectl auth can-i`, and `kubectl` verification after `rename`/`merge`/`switch`/`export`).

```bash
make e2e-kind-up
make e2e-kind
make e2e-kind-down
```

See [test/e2e/README.md](e2e/README.md) for detailed authoring and debugging instructions.

## Test Organization

```text
test/
├── e2e/
│   ├── README.md                    # E2E testing guide
│   ├── e2e_test.go                  # TestMain binary setup/auto-build
│   ├── harness_test.go              # Isolated runner, fixtures, kubeconfig assertions
│   ├── basic_test.go                # add, list, switch, delete
│   ├── delete_range_test.go         # delete range (prefix/suffix/contains)
│   ├── config_ops_test.go           # merge, rename, export, clear, global flags
│   ├── cli_meta_test.go             # version, completion, cloud error paths
│   ├── registry_helpers_test.go     # Local Git registry fixtures
│   ├── registry_lifecycle_test.go   # Registry add/list/sync/update/remove lifecycle
│   ├── registry_errors_test.go      # Registry error cases
│   ├── registry_users_test.go       # Registry users/ & clusters/ overrides
│   └── kind_test.go                 # Real Kind cluster tests (//go:build kind)
└── run-e2e.sh                       # Thin CLI wrapper for local runs
```

## CI Integration

- **Unit tests & lint**: `.github/workflows/go.yaml` on every push and PR.
- **PR / master E2E**: `.github/workflows/e2e-test.yaml` runs `e2e-go` (offline) and `e2e-kind` (single modern Kind cluster) on `ubuntu-latest`.
- **Pre-release cross-platform E2E**: `.github/workflows/release.yaml` gates `goreleaser` with `e2e-cross-platform` across `ubuntu-latest`, `macos-latest`, and `windows-latest` on `v*` tags.
