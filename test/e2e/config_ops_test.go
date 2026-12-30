package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func TestMergeCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("merge multiple positional files", func(t *testing.T) {
		t.Parallel()
		c1 := CreateSingleContextKubeconfig(t, "c1.yaml", "cluster-1", "user-1", "ctx-1")
		c2 := CreateSingleContextKubeconfig(t, "c2.yaml", "cluster-2", "user-2", "ctx-2")
		c3 := CreateSingleContextKubeconfig(t, "c3.yaml", "cluster-3", "user-3", "ctx-3")
		outPath := filepath.Join(t.TempDir(), "merged.yaml")

		MustSucceed(t, Run(t, RunOptions{}, "merge", "-y", c1, c2, c3, "--config", outPath))

		cfg := LoadKubeconfig(t, outPath)
		AssertContexts(t, cfg, "ctx-1", "ctx-2", "ctx-3")
		AssertClusters(t, cfg, "cluster-1", "cluster-2", "cluster-3")
		AssertAuthInfos(t, cfg, "user-1", "user-2", "user-3")
	})

	t.Run("merge folder skips non-kubeconfig files", func(t *testing.T) {
		t.Parallel()
		srcDir := t.TempDir()
		WriteKubeconfig(t, srcDir, "dev.yaml", BuildKubeconfig("dev", ContextSpec{
			Name: "dev", Cluster: "dev-cluster", User: "dev-user",
		}))
		WriteKubeconfig(t, srcDir, "prod.yaml", BuildKubeconfig("prod", ContextSpec{
			Name: "prod", Cluster: "prod-cluster", User: "prod-user",
		}))
		if err := os.WriteFile(filepath.Join(srcDir, "notes.txt"), []byte("not a kubeconfig"), 0o644); err != nil {
			t.Fatalf("write non-kubeconfig file: %v", err)
		}

		outPath := filepath.Join(t.TempDir(), "folder-merged.yaml")
		MustSucceed(t, Run(t, RunOptions{}, "merge", "-f", srcDir, "-y", "--config", outPath))

		cfg := LoadKubeconfig(t, outPath)
		AssertContexts(t, cfg, "dev", "prod")
	})

	t.Run("merge with context-prefix, context-template and context filter", func(t *testing.T) {
		t.Parallel()
		c1 := CreateSingleContextKubeconfig(t, "c1.yaml", "alpha", "alice", "ctx-a")
		c2 := CreateSingleContextKubeconfig(t, "c2.yaml", "beta", "bob", "ctx-b")
		outPath := filepath.Join(t.TempDir(), "templated.yaml")

		MustSucceed(t, Run(t, RunOptions{},
			"merge", "-y", c1, c2,
			"--context-prefix", "team",
			"--context-template", "cluster,user",
			"--context", "team-alpha-alice",
			"--config", outPath,
		))

		cfg := LoadKubeconfig(t, outPath)
		AssertContexts(t, cfg, "team-alpha-alice")
		AssertContextBinding(t, cfg, "team-alpha-alice", "alpha", "alice", "")
	})

	t.Run("merge without files fails", func(t *testing.T) {
		t.Parallel()
		MustFail(t, Run(t, RunOptions{}, "merge", "-y", "--config", filepath.Join(t.TempDir(), "out.yaml")))
	})
}

func TestRenameCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("rename current context updates current-context", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "rename.yaml", "old-cur", "other-ctx")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "rename", "old-cur", "new-cur"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "new-cur", "other-ctx")
		AssertCurrentContext(t, cfg, "new-cur")
		AssertContextBinding(t, cfg, "new-cur", "cluster-0", "user-0", "")
	})

	t.Run("rename non-current context with alias r preserves current-context", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "rename.yaml", "stay-cur", "old-other")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "r", "old-other", "new-other"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "stay-cur", "new-other")
		AssertCurrentContext(t, cfg, "stay-cur")
	})

	t.Run("error cases", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "rename-err.yaml", "ctx-1", "ctx-2")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "rename", "missing", "new-name"))
		MustFail(t, RunWithKubeconfig(t, cfgPath, "rename", "ctx-1", "ctx-2"))
		MustFail(t, RunWithKubeconfig(t, cfgPath, "rename", "ctx-1"))
		AssertContexts(t, LoadKubeconfig(t, cfgPath), "ctx-1", "ctx-2")
	})
}

func TestExportCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("export single and multiple contexts", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "src.yaml", "dev", "staging", "prod")
		singleOut := filepath.Join(t.TempDir(), "dev.yaml")
		multiOut := filepath.Join(t.TempDir(), "multi.yaml")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "export", "-f", singleOut, "dev"))
		singleCfg := LoadKubeconfig(t, singleOut)
		AssertContexts(t, singleCfg, "dev")
		AssertClusters(t, singleCfg, "cluster-0")
		AssertAuthInfos(t, singleCfg, "user-0")
		AssertCurrentContext(t, singleCfg, "dev")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "e", "-f", multiOut, "dev", "prod"))
		multiCfg := LoadKubeconfig(t, multiOut)
		AssertContexts(t, multiCfg, "dev", "prod")
		AssertClusters(t, multiCfg, "cluster-0", "cluster-2")
		AssertAuthInfos(t, multiCfg, "user-0", "user-2")
	})

	t.Run("export nonexistent context fails", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "src.yaml", "dev")
		outPath := filepath.Join(t.TempDir(), "empty.yaml")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "export", "-f", outPath, "missing"))
		if _, err := os.Stat(outPath); !os.IsNotExist(err) {
			t.Errorf("expected no exported file on failure, got err=%v", err)
		}
	})
}

// TestRelativeCertificatePaths verifies that relative certificate/key paths stay valid
// after add, merge, and export write contexts into another directory, and stay portable
// when exported into the same directory.
func TestRelativeCertificatePaths(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	source := filepath.Join(t.TempDir(), "team.yaml")
	content := `apiVersion: v1
kind: Config
current-context: team
clusters:
- name: team
  cluster:
    server: https://127.0.0.1:1
    certificate-authority: ca.crt
contexts:
- name: team
  context:
    cluster: team
    user: dev
users:
- name: dev
  user:
    client-certificate: pki/dev.crt
    client-key: pki/dev.key
`
	if err := os.WriteFile(source, []byte(content), 0o600); err != nil {
		t.Fatalf("write source kubeconfig: %v", err)
	}

	cases := []struct {
		name string
		args func(target string) []string
	}{
		{"add", func(target string) []string { return []string{"add", "-c", "-f", source, "--config", target} }},
		{"merge", func(target string) []string { return []string{"merge", "-y", source, "--config", target} }},
		{"export", func(target string) []string { return []string{"export", "-f", target, "team", "--config", source} }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			target := CreateSingleContextKubeconfig(t, "config", "other", "other", "other")
			MustSucceed(t, Run(t, RunOptions{}, tc.args(target)...))

			cfg := LoadKubeconfig(t, target)
			cluster := cfg.Clusters["team"]
			if cluster == nil {
				t.Fatalf("cluster %q missing in target kubeconfig", "team")
			}
			user := cfg.AuthInfos["dev"]
			if user == nil {
				t.Fatalf("user %q missing in target kubeconfig", "dev")
			}

			srcDir := filepath.Dir(source)
			if want := filepath.Join(srcDir, "ca.crt"); cluster.CertificateAuthority != want {
				t.Errorf("certificate-authority = %q, want %q", cluster.CertificateAuthority, want)
			}
			if want := filepath.Join(srcDir, "pki/dev.crt"); user.ClientCertificate != want {
				t.Errorf("client-certificate = %q, want %q", user.ClientCertificate, want)
			}
			if want := filepath.Join(srcDir, "pki/dev.key"); user.ClientKey != want {
				t.Errorf("client-key = %q, want %q", user.ClientKey, want)
			}
		})
	}

	t.Run("export same directory stays portable", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		bundle := filepath.Join(dir, "bundle")
		if err := os.Mkdir(bundle, 0o700); err != nil {
			t.Fatal(err)
		}
		bundleSource := filepath.Join(bundle, "source.yaml")
		if err := os.WriteFile(bundleSource, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		const ca = "test CA"
		if err := os.WriteFile(filepath.Join(bundle, "ca.crt"), []byte(ca), 0o600); err != nil {
			t.Fatal(err)
		}

		MustSucceed(t, Run(t, RunOptions{},
			"export", "-f", filepath.Join(bundle, "exported.yaml"), "team", "--config", bundleSource))

		moved := filepath.Join(dir, "moved")
		if err := os.Rename(bundle, moved); err != nil {
			t.Fatal(err)
		}
		cfg := LoadKubeconfig(t, filepath.Join(moved, "exported.yaml"))
		if err := clientcmd.ResolveLocalPaths(cfg); err != nil {
			t.Fatal(err)
		}
		cluster := cfg.Clusters["team"]
		if cluster == nil {
			t.Fatal("exported cluster team is missing")
		}
		got, err := os.ReadFile(cluster.CertificateAuthority)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != ca {
			t.Errorf("CA file contains %q, want %q", got, ca)
		}
	})
}

func TestClearCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("clears lapsed contexts and invalid current-context while keeping shared objects", func(t *testing.T) {
		t.Parallel()
		cfg := clientcmdapi.NewConfig()
		cfg.Clusters["valid-cluster"] = &clientcmdapi.Cluster{Server: defaultOfflineServer}
		cfg.Clusters["shared-cluster"] = &clientcmdapi.Cluster{Server: defaultOfflineServer}
		cfg.Clusters["orphan-cluster"] = &clientcmdapi.Cluster{Server: defaultOfflineServer}

		cfg.AuthInfos["valid-user"] = &clientcmdapi.AuthInfo{Token: "valid-token"}
		cfg.AuthInfos["shared-user"] = &clientcmdapi.AuthInfo{Token: "shared-token"}
		cfg.AuthInfos["orphan-user"] = &clientcmdapi.AuthInfo{Token: "orphan-token"}

		// Valid context using shared-cluster and shared-user.
		cfg.Contexts["good-ctx"] = &clientcmdapi.Context{Cluster: "shared-cluster", AuthInfo: "shared-user"}
		// Valid standalone context.
		cfg.Contexts["standalone-ctx"] = &clientcmdapi.Context{Cluster: "valid-cluster", AuthInfo: "valid-user"}
		// Broken: missing user, references shared-cluster (must NOT delete shared-cluster).
		cfg.Contexts["broken-missing-user"] = &clientcmdapi.Context{Cluster: "shared-cluster", AuthInfo: "ghost-user"}
		// Broken: missing cluster, references shared-user (must NOT delete shared-user).
		cfg.Contexts["broken-missing-cluster"] = &clientcmdapi.Context{Cluster: "ghost-cluster", AuthInfo: "shared-user"}
		// Broken: exclusive cluster/user should be pruned along with the broken contexts.
		cfg.Contexts["broken-exclusive-cluster"] = &clientcmdapi.Context{Cluster: "orphan-cluster", AuthInfo: "missing-user"}
		cfg.Contexts["broken-exclusive-user"] = &clientcmdapi.Context{Cluster: "missing-cluster", AuthInfo: "orphan-user"}
		cfg.CurrentContext = "broken-missing-user"

		cfgPath := WriteKubeconfig(t, t.TempDir(), "dirty.yaml", cfg)

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "clear", cfgPath))

		got := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, got, "good-ctx", "standalone-ctx")
		AssertClusters(t, got, "shared-cluster", "valid-cluster")
		AssertAuthInfos(t, got, "shared-user", "valid-user")
		AssertCurrentContext(t, got, "")
	})

	t.Run("no-op when kubeconfig has nothing to clear", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "clean.yaml", "ctx-1", "ctx-2")

		res := MustSucceed(t, RunWithKubeconfig(t, cfgPath, "clear"))
		AssertContains(t, res.Stdout, "There is nothing to clean")
		AssertContexts(t, LoadKubeconfig(t, cfgPath), "ctx-1", "ctx-2")
	})

	t.Run("clears multiple explicit files", func(t *testing.T) {
		t.Parallel()
		broken1 := clientcmdapi.NewConfig()
		broken1.Clusters["c1"] = &clientcmdapi.Cluster{Server: defaultOfflineServer}
		broken1.Contexts["bad-1"] = &clientcmdapi.Context{Cluster: "c1", AuthInfo: "missing"}
		file1 := WriteKubeconfig(t, t.TempDir(), "f1.yaml", broken1)

		broken2 := clientcmdapi.NewConfig()
		broken2.AuthInfos["u2"] = &clientcmdapi.AuthInfo{Token: "t2"}
		broken2.Contexts["bad-2"] = &clientcmdapi.Context{Cluster: "missing", AuthInfo: "u2"}
		file2 := WriteKubeconfig(t, t.TempDir(), "f2.yaml", broken2)

		MustSucceed(t, Run(t, RunOptions{}, "clear", file1, file2))

		AssertContexts(t, LoadKubeconfig(t, file1))
		AssertClusters(t, LoadKubeconfig(t, file1))
		AssertContexts(t, LoadKubeconfig(t, file2))
		AssertAuthInfos(t, LoadKubeconfig(t, file2))
	})
}

func TestGlobalFlags(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("config flag overrides KUBECONFIG env", func(t *testing.T) {
		t.Parallel()
		envCfg := CreateMultiContextKubeconfig(t, "env.yaml", "env-1", "env-2")
		flagCfg := CreateMultiContextKubeconfig(t, "flag.yaml", "flag-1", "flag-2")

		MustSucceed(t, RunWithKubeconfig(t, envCfg, "switch", "flag-2", "--config", flagCfg))

		AssertCurrentContext(t, LoadKubeconfig(t, flagCfg), "flag-2")
		AssertCurrentContext(t, LoadKubeconfig(t, envCfg), "env-1")
	})

	t.Run("silence-table suppresses context table output", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "silent.yaml", "ctx-1", "ctx-2")

		res := MustSucceed(t, RunWithKubeconfig(t, cfgPath, "switch", "ctx-2", "--silence-table"))
		AssertCurrentContext(t, LoadKubeconfig(t, cfgPath), "ctx-2")
		AssertNotContains(t, res.Stdout, "Cluster")
	})
}
