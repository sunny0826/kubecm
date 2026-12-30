package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func setupRegistryWithUsers(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	writeRegistryFile(t, filepath.Join(dir, "registry.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Registry
metadata:
  name: e2e-users
  description: "E2E test registry with users"
`)

	mustMkdirAll(t, filepath.Join(dir, "fragments"))
	writeRegistryFile(t, filepath.Join(dir, "fragments", "legacy-cluster.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Fragment
metadata:
  name: legacy-cluster
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10501
      name: legacy
  contexts:
    - context:
        cluster: legacy
        user: legacy
      name: legacy
  users:
    - name: legacy
      user:
        token: legacy-token
`)

	writeRegistryFile(t, filepath.Join(dir, "fragments", "shared-cluster.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Fragment
metadata:
  name: shared-cluster
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10502
      name: shared
  contexts:
    - context:
        cluster: shared
        user: shared
      name: shared
  users:
    - name: shared
      user:
        token: default-token
`)

	mustMkdirAll(t, filepath.Join(dir, "clusters"))
	writeRegistryFile(t, filepath.Join(dir, "clusters", "new-cluster.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Cluster
metadata:
  name: new-cluster
provider: static
kubeconfig: |
  apiVersion: v1
  kind: Config
  clusters:
    - cluster:
        server: https://127.0.0.1:10503
      name: new
  contexts:
    - context:
        cluster: new
        user: new
      name: new
  users:
    - name: new
      user:
        token: new-token
`)

	mustMkdirAll(t, filepath.Join(dir, "users"))
	writeRegistryFile(t, filepath.Join(dir, "users", "admin.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: User
metadata:
  name: admin
provider: static
`)
	writeRegistryFile(t, filepath.Join(dir, "users", "readonly.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: User
metadata:
  name: readonly
provider: static
`)

	mustMkdirAll(t, filepath.Join(dir, "roles"))
	writeRegistryFile(t, filepath.Join(dir, "roles", "legacy.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: legacy
contextPrefix: "e2e"
fragments:
  - legacy-cluster
  - shared-cluster
`)
	writeRegistryFile(t, filepath.Join(dir, "roles", "contexts-fragment.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: contexts-fragment
contextPrefix: "e2e"
contexts:
  - fragment: legacy-cluster
  - fragment: shared-cluster
`)
	writeRegistryFile(t, filepath.Join(dir, "roles", "contexts-cluster.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: contexts-cluster
contextPrefix: "e2e"
contexts:
  - cluster: legacy-cluster
  - cluster: new-cluster
`)
	writeRegistryFile(t, filepath.Join(dir, "roles", "with-users.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: with-users
contextPrefix: "e2e"
contexts:
  - cluster: shared-cluster
    user: admin
    name: shared-admin
  - cluster: shared-cluster
    user: readonly
    name: shared-ro
  - cluster: legacy-cluster
`)
	writeRegistryFile(t, filepath.Join(dir, "roles", "mixed.yaml"), `apiVersion: kubecm.io/v1alpha1
kind: Role
metadata:
  name: mixed
contexts:
  - cluster: new-cluster
  - cluster: legacy-cluster
    user: admin
    name: legacy-admin
  - cluster: shared-cluster
`)

	initGitRepo(t, dir)
	return dir
}

func setupRegistryUsersTest(t *testing.T) (repoDir, kubeconfig, kubecmHome string, env map[string]string) {
	t.Helper()

	repoDir = setupRegistryWithUsers(t)
	kubeconfig = CreateSingleContextKubeconfig(t, "kubeconfig", "initial-cluster", "initial-user", "initial-context")
	kubecmHome = t.TempDir()
	env = registryEnv(kubeconfig, kubecmHome)
	return
}

func TestRegistryLegacyFragmentsFormat(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "legacy"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-legacy-cluster", "e2e-shared-cluster")

	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		t.Fatalf("read kubeconfig: %v", err)
	}
	AssertContains(t, string(data), "legacy-token")
}

func TestRegistryContextsWithFragmentField(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "contexts-fragment"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-legacy-cluster", "e2e-shared-cluster")
}

func TestRegistryContextsWithClusterField(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "contexts-cluster"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-legacy-cluster", "e2e-new-cluster")

	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		t.Fatalf("read kubeconfig: %v", err)
	}
	AssertContains(t, string(data), "new-token")
}

func TestRegistryWithUserOverrides(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "with-users"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig),
		"initial-context", "e2e-shared-admin", "e2e-shared-ro", "e2e-legacy-cluster")
}

func TestRegistryMixedMode(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "mixed"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig),
		"initial-context", "new-cluster", "legacy-admin", "shared-cluster")
}

func TestRegistryUsersSwitchRole(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, kubeconfig, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "legacy"))
	AssertContexts(t, LoadKubeconfig(t, kubeconfig), "initial-context", "e2e-legacy-cluster", "e2e-shared-cluster")

	MustSucceed(t, RunWithEnv(t, env, "registry", "update", "acme", "--role", "with-users"))
	MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme"))

	AssertContexts(t, LoadKubeconfig(t, kubeconfig),
		"initial-context", "e2e-shared-admin", "e2e-shared-ro", "e2e-legacy-cluster")
}

func TestRegistrySyncDryRunWithUsers(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, _, _, env := setupRegistryUsersTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir, "--role", "with-users"))

	res := MustSucceed(t, RunWithEnv(t, env, "registry", "sync", "acme", "--dry-run"))
	AssertContains(t, res.Combined, "dry-run")
	AssertContains(t, res.Combined, "e2e-shared-admin")
}
