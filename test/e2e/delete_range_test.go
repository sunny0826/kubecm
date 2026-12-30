package e2e

import (
	"testing"
)

func TestDeleteRangeCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("prefix mode (default)", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "prefix.yaml",
			"dev-alpha", "dev-beta", "prod-alpha", "staging-dev")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "dev-", "-y"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "prod-alpha", "staging-dev")
		// dev-alpha was the current-context and was removed, so current-context must be cleared.
		AssertCurrentContext(t, cfg, "")
	})

	t.Run("suffix mode", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "suffix.yaml",
			"app-dev", "eu-prod", "us-prod", "prod-backup")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "--mode", "suffix", "prod", "-y"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "app-dev", "prod-backup")
		AssertCurrentContext(t, cfg, "app-dev")
	})

	t.Run("contains mode preserves shared cluster and user", func(t *testing.T) {
		t.Parallel()
		cfgPath := WriteKubeconfig(t, t.TempDir(), "contains.yaml", BuildKubeconfig("keep-prod",
			ContextSpec{Name: "keep-prod", Cluster: "shared-cluster", User: "shared-user"},
			ContextSpec{Name: "eu-staging-1", Cluster: "shared-cluster", User: "shared-user"},
			ContextSpec{Name: "us-staging-2", Cluster: "only-staging-cluster", User: "only-staging-user"},
		))

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "--mode", "contains", "staging", "-y"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "keep-prod")
		AssertClusters(t, cfg, "shared-cluster")
		AssertAuthInfos(t, cfg, "shared-user")
		AssertCurrentContext(t, cfg, "keep-prod")
	})

	t.Run("error cases", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "errors.yaml", "ctx-1", "ctx-2")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "-y"))
		MustFail(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "--mode", "regex", "ctx", "-y"))
		MustFail(t, RunWithKubeconfig(t, cfgPath, "delete", "range", "no-match-", "-y"))
		AssertContexts(t, LoadKubeconfig(t, cfgPath), "ctx-1", "ctx-2")
	})
}
