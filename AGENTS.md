# AGENTS.md

KubeCM (`kubecm`) is a Kubernetes kubeconfig manager CLI in Go, built on Cobra
(`github.com/spf13/cobra`) and `k8s.io/client-go`. It manages local kubeconfig
files interactively and non-interactively, fetches kubeconfigs from cloud
providers, and syncs team kubeconfigs from Git-backed registries.

**Read [CONTRIBUTING.md](CONTRIBUTING.md) and [test/e2e/README.md](test/e2e/README.md) before changing code.**

## Layout

- `main.go`: CLI entry point and `client-go` auth plugin imports (`azure`, `gcp`, `oidc`).
- `cmd/`: Cobra subcommands (`add`, `alias`, `clear`, `cloud`, `completion`, `create`, `delete`, `docs`, `export`, `list`, `merge`, `namespace`, `registry`, `rename`, `switch`, `version`) and shared kubeconfig/UI helpers in `cmd/utils.go`.
- `pkg/cloud/`: Cloud provider adapters (`aliyun`, `aws`, `azure`, `rancher`, `tencent`) implementing `cloud.Cluster`.
- `pkg/registry/`: Git-backed registry config (`~/.kubecm/config.yaml`), Git clone/pull, template rendering, and sync logic.
- `pkg/update/`: GitHub release update check.
- `version/`: Build version metadata and OS-specific `KUBECONFIG` path splitters.
- `hack/docgen/gen.go`: Cobra Markdown generator for `docs/en-us/cli/`.
- `test/e2e/`: Black-box Go E2E tests (offline by default; live-cluster tests behind `//go:build kind`).
- `docs/en-us/`: Documentation website sources (`https://kubecm.cloud`).

## Hard rules

- **No cgo; cross-platform builds must pass.** Releases build with
  `CGO_ENABLED=0` for `linux`, `darwin`, and `windows` (`.goreleaser.yml`), and
  pre-release E2E tests run on Ubuntu, macOS, and Windows
  (`.github/workflows/release.yaml`). Always use `filepath.Join` and
  platform-aware path list separators (`KubeconfigSplitter` /
  `os.PathListSeparator`); never assume `/` or `:` or POSIX-only shells in
  cross-platform code or tests.
- **Use the pinned toolchain in `mise.toml`.** `go.mod` sets the minimum Go
  version (`1.25.0`), while `mise.toml` pins the exact versions of `go`,
  `golangci-lint`, `actionlint`, `shellcheck`, `kind`, and `kubectl` with
  `GOTOOLCHAIN = "local"`. Run checks through `mise exec -- ...` (or an
  activated `mise` shell) so local results match CI.
- **Never corrupt or leak user kubeconfigs.** Mutations to a kubeconfig must
  preserve unrelated contexts, shared clusters, and shared auth infos (see
  `CheckValidContext` in `cmd/utils.go` and conflict handling in
  `pkg/registry/sync.go`), and must resolve relative local paths before writing
  to a new file location (`clientcmd.ResolveLocalPaths`). Tests must isolate
  `KUBECONFIG` and `KUBECM_HOME` inside `t.TempDir()` and never read or modify
  host files.
- **Keep generated CLI docs in sync.** Whenever commands, subcommands, flags,
  or help text change, run `mise exec -- make doc-gen` to regenerate
  `docs/en-us/cli/*.md`. Never hand-edit generated files under `docs/en-us/cli/`.
  (`hack/docgen/gen.go` intentionally excludes `completion` and `namespace`.)
- **Keep diffs strictly scoped.** `make test` runs `go fmt ./...`, which can
  reformat unrelated files on `master`. Do not commit drive-by formatting edits
  in files your change does not touch.
- **Honest verification and mandatory AI disclosure.** Report the exact commands
  you ran, the OS you tested on, and anything you skipped—never fabricate or
  overstate test results. Fill in every section of
  `.github/pull_request_template.md`, keep it concise, and never remove the
  **AI disclosure** section: name your tool and exact model, state what it was
  used for, and only check the human-review box when a human has read every line
  and can explain it.

## Commands

```sh
mise trust && mise install                                      # install pinned Go, linters, kind, kubectl
mise exec -- make test                                          # go fmt, go vet, and race tests for ./cmd/... only
mise exec -- go test -race ./pkg/...                            # race tests for pkg/{cloud,registry,update}
mise exec -- go test -short ./...                               # fast unit test pass (skips E2E)
mise exec -- go mod tidy -diff                                  # verify go.mod and go.sum are tidy (checked in CI)
mise exec -- golangci-lint run ./...                            # lint with .golangci.yml (govet, ineffassign, tagliatelle)
mise exec -- actionlint                                         # validate GitHub Actions workflows
mise exec -- shellcheck test/run-e2e.sh hack/kubectl-plugin-completion/kubectl_complete-kc.sh
CGO_ENABLED=0 mise exec -- go build ./...                       # build for host OS
CGO_ENABLED=0 GOOS=linux mise exec -- go build ./...            # cross-compile check (Linux)
CGO_ENABLED=0 GOOS=windows mise exec -- go build ./...          # cross-compile check (Windows)
CGO_ENABLED=0 GOOS=darwin mise exec -- go build ./...           # cross-compile check (macOS)
mise exec -- make e2e-test                                      # build bin/kubecm and run offline Go E2E tests
mise exec -- make e2e-kind-up && mise exec -- make e2e-kind     # real-cluster E2E tests (requires Docker, kind, kubectl)
mise exec -- make e2e-kind-down                                 # delete local Kind E2E cluster
mise exec -- make doc-gen                                       # regenerate docs/en-us/cli/*.md after CLI changes
```

Note: `make test` only runs `./cmd/...`. Always run `go test -race ./pkg/...`
alongside it, matching `.github/workflows/go.yaml`.

## Conventions

- **Never write `[skip ci]`** (or `[ci skip]`, `[no ci]`) in a commit message or
  body: GitHub skips workflow runs for that push.
- **Commits and PR scope:** Follow Conventional Commits (`feat:`, `fix:`,
  `docs:`, `test:`, `chore:`) so `.goreleaser.yml` groups release notes
  correctly. Keep each PR focused on a single issue or feature; discuss larger
  CLI or architecture changes in an issue first.
- **Adding or modifying CLI commands:** Implement commands in `cmd/<name>.go`
  conforming to `Command` (`Init()`, `CobraCmd()`) in `cmd/command.go` and
  register them in `NewBaseCommand()` (`cmd/cmd.go`). Keep
  `flags.Lookup("config").DefValue = "$HOME/.kube/config"` in `cmd/root.go` so
  `make doc-gen` produces identical output regardless of `$HOME`.
- **Interactive UI testability:** Route interactive selection and prompt flows
  through `SelectRunner` and `PromptRunner` (`cmd/utils.go`) so unit tests run
  without a TTY.
- **Registry backward compatibility:** Local registry state lives in
  `~/.kubecm/config.yaml` (overridable via `KUBECM_HOME` in
  `pkg/registry/config.go`). Preserve backward-compatible YAML aliases such as
  `fragments` / `fragment` (`pkg/registry/types.go`) unless a breaking change is
  explicitly planned.
- **Linters:** `.golangci.yml` enables `govet`, `ineffassign`, and
  `tagliatelle`. Use camelCase struct tags unless an external schema requires a
  targeted `//nolint:tagliatelle` comment (as in `pkg/update/update.go`).
- **Testing:** Reproduce bugs with a failing test before fixing them whenever a
  local test path exists. Put unit tests next to the implementation in `cmd/` or
  `pkg/`, and black-box CLI tests in `test/e2e/` following `test/e2e/README.md`:
  prefer structural kubeconfig assertions (`LoadKubeconfig` + `Assert*`) over
  raw output substring checks, keep test files focused and under 500 lines, and
  place live-cluster tests behind `//go:build kind` with `t.Cleanup`.
