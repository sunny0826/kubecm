package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// setupRegistryGitRepo creates a local git repository with a valid registry structure
// containing only static fragments (no cloud API calls needed).
func setupRegistryGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	writeRegistryFile(t, filepath.Join(dir, "registry.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Registry
metadata:
  name: e2e-test
  description: "E2E test registry"
variables:
  - name: Username
    description: "Test username"
    required: true
`)

	mustMkdirAll(t, filepath.Join(dir, "roles"))
	writeRegistryFile(t, filepath.Join(dir, "roles", "devops.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: devops
  description: "DevOps - all clusters"
contextPrefix: "e2e"
fragments:
  - cluster-a
  - cluster-b
`)

	writeRegistryFile(t, filepath.Join(dir, "roles", "readonly.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: readonly
  description: "Read-only - single cluster"
contextPrefix: "e2e"
fragments:
  - cluster-a
`)

	mustMkdirAll(t, filepath.Join(dir, "fragments"))
	writeRegistryFile(t, filepath.Join(dir, "fragments", "cluster-a.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Fragment
metadata:
  name: cluster-a
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10443
      name: cluster-a
  contexts:
    - context:
        cluster: cluster-a
        user: cluster-a
      name: cluster-a
  users:
    - name: cluster-a
      user:
        token: "{{ .Username }}-token-a"
`)

	writeRegistryFile(t, filepath.Join(dir, "fragments", "cluster-b.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Fragment
metadata:
  name: cluster-b
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10444
      name: cluster-b
  contexts:
    - context:
        cluster: cluster-b
        user: cluster-b
      name: cluster-b
  users:
    - name: cluster-b
      user:
        token: default-token-b
`)

	initGitRepo(t, dir)
	return dir
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func writeRegistryFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGitCommand(t, dir, "init", "-b", "main")
	runGitCommand(t, dir, "add", ".")
	runGitCommand(t, dir, "commit", "-m", "initial commit")
}

func runGitCommand(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=E2E Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=E2E Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func registryEnv(kubeconfigPath, kubecmHome string) map[string]string {
	return map[string]string{
		"KUBECONFIG":  kubeconfigPath,
		"KUBECM_HOME": kubecmHome,
	}
}

func setupRegistryTest(t *testing.T) (repoDir, kubeconfig, kubecmHome string, env map[string]string) {
	t.Helper()

	repoDir = setupRegistryGitRepo(t)
	kubeconfig = CreateSingleContextKubeconfig(t, "kubeconfig", "initial-cluster", "initial-user", "initial-context")
	kubecmHome = t.TempDir()
	env = registryEnv(kubeconfig, kubecmHome)
	return
}
