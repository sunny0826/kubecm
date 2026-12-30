# E2E Testing Guide for KubeCM

End-to-end tests execute the compiled `kubecm` binary as a black box and verify both CLI outputs and the resulting kubeconfig files parsed via `k8s.io/client-go/tools/clientcmd`.

## Running Tests Locally

### Offline Go E2E (Default, No Docker Required)

```bash
# Build bin/kubecm and run all offline E2E tests
make e2e-test

# Or run directly — TestMain automatically builds a temp kubecm binary
go test -v ./test/e2e/...

# Or use the helper script
./test/run-e2e.sh -v
```

### Kind Real-Cluster Go E2E (`-tags=kind`)

Requires `kind`, `kubectl`, and a running Docker daemon.

```bash
# 1. Start a single test cluster (default name: kubecm-e2e)
make e2e-kind-up

# 2. Run Kind E2E tests
make e2e-kind

# 3. Clean up
make e2e-kind-down
```

You can also point at an existing cluster or kubeconfig file:

```bash
KIND_CLUSTER_NAME=my-cluster make e2e-kind
KIND_KUBECONFIG=/path/to/kind.yaml make e2e-kind
./test/run-e2e.sh --kind -v
```

### Targeted Runs

```bash
# Run a single test
go test -v -run TestClearCommand ./test/e2e/...

# Skip E2E tests in short mode
go test -short ./...
```

## Architecture

- **`e2e_test.go`**: `TestMain` uses `KUBECM_BIN` if provided, or compiles the repo into a temporary directory automatically (`.exe` on Windows).
- **`harness_test.go`**:
  - `Run` / `RunWithKubeconfig` / `RunWithEnv`: strips inherited `KUBECONFIG`, `KUBECM_HOME`, and `KUBECM_DISABLE_K8S_MORE_INFO` so host files never leak into tests; captures `Stdout`, `Stderr`, `Combined`, and `ExitCode` with a command timeout.
  - `BuildKubeconfig` / `WriteKubeconfig` / `CreateSingleContextKubeconfig` / `CreateMultiContextKubeconfig`: type-safe fixture builders defaulting to `https://127.0.0.1:1` so offline `kubecm list` fails fast without DNS timeouts.
  - `LoadKubeconfig` + `AssertCurrentContext` / `AssertContexts` / `AssertClusters` / `AssertAuthInfos` / `AssertContextBinding`: structural kubeconfig assertions.
- **`kind_test.go` (`//go:build kind`)**: copies the Kind kubeconfig into `t.TempDir()` per test, runs real-cluster checks (`list` summary, `ns`, `create` + `kubectl auth can-i`, and `kubectl` verification after `rename`/`merge`/`switch`/`export`), and cleans up created CSR/RoleBinding objects via `t.Cleanup`.

## Writing New E2E Tests

```go
func TestExampleCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	cfgPath := CreateMultiContextKubeconfig(t, "test.yaml", "ctx-1", "ctx-2")
	MustSucceed(t, RunWithKubeconfig(t, cfgPath, "switch", "ctx-2"))

	cfg := LoadKubeconfig(t, cfgPath)
	AssertCurrentContext(t, cfg, "ctx-2")
	AssertContexts(t, cfg, "ctx-1", "ctx-2")
}
```

### Guidelines

1. Prefer structural kubeconfig assertions (`LoadKubeconfig` + `Assert*`) over raw substring checks on `kubecm list` output.
2. Always use `filepath.Join` and `os.PathListSeparator` so tests pass on Linux, macOS, and Windows (enforced before every release in `.github/workflows/release.yaml`).
3. Keep test files focused and under 500 lines.
4. Put tests requiring a live Kubernetes API server behind `//go:build kind` in `kind_test.go` (or `kind_*_test.go`), and clean up cluster resources in `t.Cleanup`.
