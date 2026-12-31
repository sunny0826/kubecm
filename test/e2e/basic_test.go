package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func TestAddCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("add single context with cover", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incoming := CreateSingleContextKubeconfig(t, "add.yaml", "dev-cluster", "dev-user", "dev-ctx")

		MustSucceed(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", incoming))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "dev-ctx")
		AssertClusters(t, cfg, "init-cluster", "dev-cluster")
		AssertAuthInfos(t, cfg, "init-user", "dev-user")
		AssertCurrentContext(t, cfg, "init-ctx")
		AssertContextBinding(t, cfg, "dev-ctx", "dev-cluster", "dev-user", "")
	})

	t.Run("add with context-prefix", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incoming := CreateSingleContextKubeconfig(t, "add.yaml", "staging-cluster", "staging-user", "staging")

		MustSucceed(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", incoming, "--context-prefix", "eu"))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "eu-staging")
		AssertContextBinding(t, cfg, "eu-staging", "staging-cluster", "staging-user", "")
	})

	t.Run("context-name overrides context-prefix and context-template", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incoming := CreateSingleContextKubeconfig(t, "add.yaml", "raw-cluster", "raw-user", "raw-ctx")

		MustSucceed(t, RunWithKubeconfig(t, mainCfg,
			"add", "-cf", incoming,
			"--context-name", "custom-override",
			"--context-prefix", "ignored-prefix",
			"--context-template", "cluster,user",
		))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "custom-override")
		AssertContextBinding(t, cfg, "custom-override", "raw-cluster", "raw-user", "")
	})

	t.Run("add with context-template", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incoming := CreateSingleContextKubeconfig(t, "add.yaml", "prod-cluster", "alice", "default-ctx")

		MustSucceed(t, RunWithKubeconfig(t, mainCfg,
			"add", "-cf", incoming,
			"--context-template", "cluster,user",
		))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "prod-cluster-alice")
	})

	t.Run("selective context import", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incoming := CreateMultiContextKubeconfig(t, "multi.yaml", "keep-me", "skip-me")

		MustSucceed(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", incoming, "--context", "keep-me"))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "keep-me")
	})

	t.Run("insecure-skip-tls-verify clears CA data", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		incomingCfg := BuildKubeconfig("tls-ctx", ContextSpec{
			Name:                     "tls-ctx",
			Cluster:                  "tls-cluster",
			User:                     "tls-user",
			CertificateAuthorityData: []byte("fake-ca-cert"),
		})
		incoming := WriteKubeconfig(t, t.TempDir(), "tls.yaml", incomingCfg)

		MustSucceed(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", incoming, "--insecure-skip-tls-verify"))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "tls-ctx")
		cluster := cfg.Clusters["tls-cluster"]
		if cluster == nil {
			t.Fatalf("expected cluster tls-cluster in kubeconfig")
		}
		if !cluster.InsecureSkipTLSVerify {
			t.Errorf("expected InsecureSkipTLSVerify=true")
		}
		if len(cluster.CertificateAuthorityData) != 0 {
			t.Errorf("expected CertificateAuthorityData cleared, got %q", cluster.CertificateAuthorityData)
		}
	})

	t.Run("add from stdin", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")
		stdinCfg := BuildKubeconfig("stdin-ctx", ContextSpec{
			Name:    "stdin-ctx",
			Cluster: "stdin-cluster",
			User:    "stdin-user",
		})
		raw, err := clientcmd.Write(*stdinCfg)
		if err != nil {
			t.Fatalf("marshal stdin kubeconfig: %v", err)
		}

		MustSucceed(t, Run(t, RunOptions{
			Env:   map[string]string{"KUBECONFIG": mainCfg},
			Stdin: string(raw),
		}, "add", "-cf", "-"))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "init-ctx", "stdin-ctx")
	})

	t.Run("does not attach new context to leftover cluster or user", func(t *testing.T) {
		t.Parallel()
		base := BuildKubeconfig("existing-ctx", ContextSpec{
			Name:    "existing-ctx",
			Cluster: "existing-cluster",
			User:    "existing-user",
			Server:  "https://127.0.0.1:10001",
			Token:   "existing-token",
		})
		// Simulate entries left behind by `kubectl config delete-context`.
		base.Clusters["shared-name"] = &clientcmdapi.Cluster{Server: "https://127.0.0.1:10002"}
		base.AuthInfos["shared-user"] = &clientcmdapi.AuthInfo{Token: "stale-leftover-token"}
		mainCfg := WriteKubeconfig(t, t.TempDir(), "main.yaml", base)

		incoming := WriteKubeconfig(t, t.TempDir(), "incoming.yaml", BuildKubeconfig("new-ctx", ContextSpec{
			Name:    "new-ctx",
			Cluster: "shared-name",
			User:    "shared-user",
			Server:  "https://127.0.0.1:10003",
			Token:   "fresh-incoming-token",
		}))

		MustSucceed(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", incoming))

		cfg := LoadKubeconfig(t, mainCfg)
		AssertContexts(t, cfg, "existing-ctx", "new-ctx")

		newCtx := cfg.Contexts["new-ctx"]
		if newCtx == nil {
			t.Fatalf("expected new-ctx in kubeconfig")
		}
		if newCtx.Cluster == "shared-name" {
			t.Errorf("new-ctx should not reuse leftover cluster name %q", newCtx.Cluster)
		}
		if newCtx.AuthInfo == "shared-user" {
			t.Errorf("new-ctx should not reuse leftover user name %q", newCtx.AuthInfo)
		}
		if got := cfg.Clusters[newCtx.Cluster].Server; got != "https://127.0.0.1:10003" {
			t.Errorf("new-ctx cluster server = %q, want %q", got, "https://127.0.0.1:10003")
		}
		if got := cfg.AuthInfos[newCtx.AuthInfo].Token; got != "fresh-incoming-token" {
			t.Errorf("new-ctx user token = %q, want %q", got, "fresh-incoming-token")
		}
		if got := cfg.Clusters["shared-name"].Server; got != "https://127.0.0.1:10002" {
			t.Errorf("leftover cluster should stay intact, got %q", got)
		}
	})

	t.Run("error cases", func(t *testing.T) {
		t.Parallel()
		mainCfg := CreateSingleContextKubeconfig(t, "main.yaml", "init-cluster", "init-user", "init-ctx")

		MustFail(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", filepath.Join(t.TempDir(), "missing.yaml")))
		MustFail(t, RunWithKubeconfig(t, mainCfg, "add", "-cf", mainCfg, "--context-template", "invalid-attr"))
	})
}

func TestListCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("list aliases and keyword filters", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "multi.yaml", "dev-ctx", "prod-ctx", "staging-ctx")

		for _, cmdName := range []string{"list", "ls", "l"} {
			res := MustSucceed(t, RunWithKubeconfig(t, cfgPath, cmdName))
			for _, want := range []string{"dev-ctx", "prod-ctx", "staging-ctx"} {
				AssertContains(t, res.Stdout, want)
			}
		}

		filtered := MustSucceed(t, RunWithKubeconfig(t, cfgPath, "list", "dev", "prod"))
		AssertContains(t, filtered.Stdout, "dev-ctx")
		AssertContains(t, filtered.Stdout, "prod-ctx")
		AssertNotContains(t, filtered.Stdout, "staging-ctx")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "list", "does-not-exist"))
	})

	t.Run("short-server and no-server flags", func(t *testing.T) {
		t.Parallel()
		longServer := "https://very-long-domain-name-that-should-be-shortened-in-table-output.invalid:6443"
		cfgPath := WriteKubeconfig(t, t.TempDir(), "long.yaml", BuildKubeconfig("long-ctx", ContextSpec{
			Name:    "long-ctx",
			Cluster: "long-cluster",
			User:    "long-user",
			Server:  longServer,
		}))

		shortRes := MustSucceed(t, RunWithKubeconfig(t, cfgPath, "list", "--short-server"))
		AssertContains(t, shortRes.Stdout, "long-ctx")
		AssertContains(t, shortRes.Stdout, "SERVER")
		AssertContains(t, shortRes.Stdout, "https://very-long-domain-na...")
		AssertNotContains(t, shortRes.Stdout, longServer)

		noServerRes := MustSucceed(t, RunWithKubeconfig(t, cfgPath, "list", "--no-server"))
		AssertContains(t, noServerRes.Stdout, "long-ctx")
		AssertNotContains(t, noServerRes.Stdout, "SERVER")
		AssertNotContains(t, noServerRes.Stdout, "very-long-domain-name")
	})

	t.Run("lists contexts across multi-file KUBECONFIG", func(t *testing.T) {
		t.Parallel()
		cfgA := CreateSingleContextKubeconfig(t, "a.yaml", "cluster-a", "user-a", "ctx-from-a")
		cfgB := CreateSingleContextKubeconfig(t, "b.yaml", "cluster-b", "user-b", "ctx-from-b")
		joined := strings.Join([]string{cfgA, cfgB}, string(os.PathListSeparator))

		res := MustSucceed(t, RunWithKubeconfig(t, joined, "list"))
		AssertContains(t, res.Stdout, "ctx-from-a")
		AssertContains(t, res.Stdout, "ctx-from-b")
	})

	t.Run("ignores empty entries in multi-file KUBECONFIG", func(t *testing.T) {
		t.Parallel()
		cfgA := CreateSingleContextKubeconfig(t, "a.yaml", "cluster-a", "user-a", "ctx-from-a")
		cfgB := CreateSingleContextKubeconfig(t, "b.yaml", "cluster-b", "user-b", "ctx-from-b")
		joined := strings.Join([]string{"", cfgA, "", cfgB, ""}, string(os.PathListSeparator))

		res := MustSucceed(t, RunWithKubeconfig(t, joined, "list"))
		AssertContains(t, res.Stdout, "ctx-from-a")
		AssertContains(t, res.Stdout, "ctx-from-b")
		if strings.Index(res.Stdout, "ctx-from-a") > strings.Index(res.Stdout, "ctx-from-b") {
			t.Fatalf("contexts should follow KUBECONFIG file order\noutput:\n%s", res.Stdout)
		}
	})

	t.Run("fails when KUBECONFIG has no file entries", func(t *testing.T) {
		t.Parallel()
		sep := string(os.PathListSeparator)
		res := MustFail(t, RunWithKubeconfig(t, sep+sep, "list"))
		AssertContains(t, res.Combined, "no kubeconfig files found")
	})
}

func TestSwitchCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("switch updates current-context and supports aliases", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "switch.yaml", "ctx-1", "ctx-2", "ctx-3")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "switch", "ctx-2"))
		AssertCurrentContext(t, LoadKubeconfig(t, cfgPath), "ctx-2")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "s", "ctx-3"))
		AssertCurrentContext(t, LoadKubeconfig(t, cfgPath), "ctx-3")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "sw", "ctx-1"))
		AssertCurrentContext(t, LoadKubeconfig(t, cfgPath), "ctx-1")
	})

	t.Run("error cases", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "switch.yaml", "ctx-1", "ctx-2")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "switch", "missing-ctx"))
		MustFail(t, RunWithKubeconfig(t, cfgPath, "switch", "ctx-1", "ctx-2"))
		AssertCurrentContext(t, LoadKubeconfig(t, cfgPath), "ctx-1")
	})
}

func TestDeleteCommand(t *testing.T) {
	skipIfShort(t)
	t.Parallel()

	t.Run("delete non-current context keeps current-context", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "del.yaml", "ctx-1", "ctx-2", "ctx-3")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "ctx-2"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "ctx-1", "ctx-3")
		AssertClusters(t, cfg, "cluster-0", "cluster-2")
		AssertAuthInfos(t, cfg, "user-0", "user-2")
		AssertCurrentContext(t, cfg, "ctx-1")
	})

	t.Run("delete current context clears current-context", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "del-cur.yaml", "ctx-1", "ctx-2")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "d", "ctx-1"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "ctx-2")
		AssertCurrentContext(t, cfg, "")
	})

	t.Run("delete preserves shared cluster and user", func(t *testing.T) {
		t.Parallel()
		cfgPath := WriteKubeconfig(t, t.TempDir(), "shared.yaml", BuildKubeconfig("ctx-a",
			ContextSpec{Name: "ctx-a", Cluster: "shared-cluster", User: "shared-user"},
			ContextSpec{Name: "ctx-b", Cluster: "shared-cluster", User: "shared-user"},
		))

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "ctx-b"))

		cfg := LoadKubeconfig(t, cfgPath)
		AssertContexts(t, cfg, "ctx-a")
		AssertClusters(t, cfg, "shared-cluster")
		AssertAuthInfos(t, cfg, "shared-user")
	})

	t.Run("delete multiple contexts and handle nonexistent", func(t *testing.T) {
		t.Parallel()
		cfgPath := CreateMultiContextKubeconfig(t, "del-multi.yaml", "ctx-1", "ctx-2", "ctx-3")

		MustSucceed(t, RunWithKubeconfig(t, cfgPath, "delete", "ctx-2", "ctx-3"))
		AssertContexts(t, LoadKubeconfig(t, cfgPath), "ctx-1")

		MustFail(t, RunWithKubeconfig(t, cfgPath, "delete", "does-not-exist"))
	})
}
