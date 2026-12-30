package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

var kubecmBin string

// TestMain resolves or builds the kubecm binary once for the entire E2E suite.
func TestMain(m *testing.M) {
	cleanup, err := setupBinary()
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e setup failed: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	cleanup()
	os.Exit(code)
}

func setupBinary() (func(), error) {
	if envBin := os.Getenv("KUBECM_BIN"); envBin != "" {
		absBin, err := filepath.Abs(envBin)
		if err != nil {
			return nil, fmt.Errorf("resolve KUBECM_BIN %q: %w", envBin, err)
		}
		if _, err := os.Stat(absBin); err != nil {
			return nil, fmt.Errorf("KUBECM_BIN %q not accessible: %w", absBin, err)
		}
		kubecmBin = absBin
		return func() {}, nil
	}

	repoRoot, err := findRepoRoot()
	if err != nil {
		return nil, err
	}

	tmpDir, err := os.MkdirTemp("", "kubecm-e2e-bin-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir for binary: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }

	binName := "kubecm"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binName)

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		cleanup()
		return nil, fmt.Errorf("build kubecm binary: %w\n%s", err, output)
	}

	kubecmBin = binPath
	return cleanup, nil
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not locate go.mod from working directory")
		}
		dir = parent
	}
}
