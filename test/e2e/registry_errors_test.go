package e2e

import (
	"path/filepath"
	"testing"
)

func TestRegistryAddDuplicate(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, _, _, env := setupRegistryTest(t)

	MustSucceed(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=testuser"))

	res := MustFail(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "devops", "--var", "Username=testuser"))
	AssertContains(t, res.Combined, "already exists")
}

func TestRegistryAddMissingRole(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	repoDir, _, _, env := setupRegistryTest(t)

	res := MustFail(t, RunWithEnv(t, env,
		"registry", "add", "--name", "acme", "--url", repoDir,
		"--role", "nonexistent", "--var", "Username=testuser"))
	AssertContains(t, res.Combined, "nonexistent")
}

func TestRegistrySyncNoRegistries(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	kubeconfig := filepath.Join(t.TempDir(), "kubeconfig")
	env := registryEnv(kubeconfig, t.TempDir())

	res := MustFail(t, RunWithEnv(t, env, "registry", "sync", "--all"))
	AssertContains(t, res.Combined, "no registries configured")
}

func TestRegistryRemoveNotFound(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	_, _, _, env := setupRegistryTest(t)

	res := MustFail(t, RunWithEnv(t, env, "registry", "remove", "nonexistent"))
	AssertContains(t, res.Combined, "not found")
}
