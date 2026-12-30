package e2e

import (
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	res := MustSucceed(t, Run(t, RunOptions{}, "version"))
	AssertContains(t, res.Combined, "Version")
}

func TestCompletionCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			res := MustSucceed(t, Run(t, RunOptions{}, "completion", shell))
			if strings.TrimSpace(res.Stdout) == "" {
				t.Errorf("expected non-empty %s completion script", shell)
			}
		})
	}

	t.Run("invalid shell fails", func(t *testing.T) {
		t.Parallel()
		MustFail(t, Run(t, RunOptions{}, "completion", "unsupported-shell"))
	})
}

func TestCloudCommandErrors(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	cfgPath := CreateSingleContextKubeconfig(t, "cloud.yaml", "c1", "u1", "ctx1")
	res := MustFail(t, RunWithKubeconfig(t, cfgPath, "cloud", "list", "--provider", "unknown-cloud"))
	AssertContains(t, res.Combined, "not supported")
}
