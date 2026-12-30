package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRegistryFullLifecycle tests add -> list -> sync dry-run -> sync -> update role -> sync -> remove.
func TestRegistryFullLifecycle(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryTest(t)

	t.Run("add", func(t *testing.T) {
		res := MustSucceed(t, RunWithEnv(t, env,
			"registry", "add",
			"--name", "acme",
			"--url", repoDir,
			"--role", "devops",
			"--var", "Username=testuser",
		))
		AssertContains(t, res.Combined, "e2e-cluster-a")
		AssertContains(t, res.Combined, "e2e-cluster-b")
		AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-cluster-a", "e2e-cluster-b")
	})

	t.Run("registry-list", func(t *testing.T) {
		res := MustSucceed(t, RunWithEnv(t, env, "registry", "list"))
		AssertContains(t, res.Combined, "acme")
		AssertContains(t, res.Combined, "devops")
	})

	t.Run("sync-dry-run", func(t *testing.T) {
		res := MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme", "--dry-run"))
		AssertContains(t, res.Combined, "dry-run")
	})

	t.Run("sync", func(t *testing.T) {
		MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme"))
	})

	t.Run("update-role-and-sync", func(t *testing.T) {
		res := MustSucceed(t, RunWithEnv(t, env, "registry", "update", "acme", "--role", "readonly"))
		AssertContains(t, res.Combined, "updated")

		MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme"))
		AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-cluster-a")
	})

	t.Run("remove-and-verify-empty", func(t *testing.T) {
		MustSucceed(t, RunWithEnv(t, env, "registry", "remove", "acme"))
		AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context")

		listRes := MustSucceed(t, RunWithEnv(t, env, "registry", "list"))
		AssertContains(t, listRes.Combined, "No registries configured")
	})
}

func TestRegistryRemoveKeepContexts(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=testuser"))

	MustSucceed(t, RunWithEnv(t, env, "registry", "remove", "acme", "--keep-contexts"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-cluster-a", "e2e-cluster-b")

	res := MustSucceed(t, RunWithEnv(t, env, "registry", "list"))
	AssertContains(t, res.Combined, "No registries configured")
}

func TestRegistrySyncAll(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, _, _, env := setupRegistryTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=testuser"))

	res := MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "--all"))
	AssertContains(t, res.Combined, "acme")
}

func TestRegistryTemplateVariables(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=e2euser"))

	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		t.Fatalf("read kubeconfig: %v", err)
	}
	AssertContains(t, string(data), "e2euser-token-a")
}

func TestRegistryNoPrefix(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	dir := t.TempDir()
	writeRegistryFile(t, filepath.Join(dir, "registry.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Registry
metadata:
  name: noprefix
`)
	mustMkdirAll(t, filepath.Join(dir, "roles"))
	writeRegistryFile(t, filepath.Join(dir, "roles", "plain.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: plain
fragments:
  - server-alpha
`)
	mustMkdirAll(t, filepath.Join(dir, "fragments"))
	writeRegistryFile(t, filepath.Join(dir, "fragments", "server-alpha.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Fragment
metadata:
  name: server-alpha
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10445
      name: server-alpha
  contexts:
    - context:
        cluster: server-alpha
        user: server-alpha
      name: server-alpha
  users:
    - name: server-alpha
      user:
        token: alpha-token
`)
	initGitRepo(t, dir)

	kubeconfig := CreateSingleContextKubeconfig(t, "kubeconfig", "initial-cluster", "initial-user", "initial-context")
	env := registryEnv(kubeconfig, t.TempDir())

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "noprefix", "--url", dir, "--role", "plain"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "server-alpha")
}

func TestRegistryUpdateVariable(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=olduser"))

	res := MustSucceed(t, RunWithEnv(t, env, "registry", "update", "acme", "--var", "Username=newuser"))
	AssertContains(t, res.Combined, "updated")

	MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme"))
	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		t.Fatalf("read kubeconfig: %v", err)
	}
	AssertContains(t, string(data), "newuser-token-a")
}
