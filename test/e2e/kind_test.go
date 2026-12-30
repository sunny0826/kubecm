//go:build kind

package e2e

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const defaultKindClusterName = "kubecm-e2e"

// isolatedKindKubeconfig loads a Kind cluster kubeconfig from KIND_KUBECONFIG
// (or via `kind get kubeconfig`) and copies it into t.TempDir() so each test
// can freely mutate its kubeconfig without affecting other tests.
func isolatedKindKubeconfig(t *testing.T) (kubeconfigPath, contextName string) {
	t.Helper()

	var raw []byte
	var err error

	if src := os.Getenv("KIND_KUBECONFIG"); src != "" {
		raw, err = os.ReadFile(src)
		if err != nil {
			t.Fatalf("read KIND_KUBECONFIG %q: %v", src, err)
		}
	} else {
		clusterName := os.Getenv("KIND_CLUSTER_NAME")
		if clusterName == "" {
			clusterName = defaultKindClusterName
		}
		if _, lookErr := exec.LookPath("kind"); lookErr != nil {
			t.Fatalf("kind binary not found in PATH and KIND_KUBECONFIG is unset: %v", lookErr)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		raw, err = exec.CommandContext(ctx, "kind", "get", "kubeconfig", "--name", clusterName).CombinedOutput()
		if err != nil {
			t.Fatalf("kind get kubeconfig --name %s failed: %v\n%s", clusterName, err, raw)
		}
	}

	kubeconfigPath = filepath.Join(t.TempDir(), "kind-kubeconfig.yaml")
	if err := os.WriteFile(kubeconfigPath, raw, 0o600); err != nil {
		t.Fatalf("write isolated kind kubeconfig: %v", err)
	}

	cfg := LoadKubeconfig(t, kubeconfigPath)
	if cfg.CurrentContext == "" {
		t.Fatalf("kind kubeconfig has empty current-context")
	}
	return kubeconfigPath, cfg.CurrentContext
}

func runKubectl(t *testing.T, kubeconfigPath string, args ...string) (string, error) {
	t.Helper()

	if _, err := exec.LookPath("kubectl"); err != nil {
		t.Fatalf("kubectl binary not found in PATH: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fullArgs := append([]string{"--kubeconfig", kubeconfigPath}, args...)
	cmd := exec.CommandContext(ctx, "kubectl", fullArgs...)
	out, err := cmd.CombinedOutput()
	t.Logf("kubectl %s (err=%v)\n%s", strings.Join(fullArgs, " "), err, out)
	return string(out), err
}

func TestKindClusterConnectivityAndMoreInfo(t *testing.T) {
	kubeconfig, ctxName := isolatedKindKubeconfig(t)

	t.Run("list reports cluster status and summary", func(t *testing.T) {
		res := MustSucceed(t, RunWithKubeconfig(t, kubeconfig, "list"))
		AssertContains(t, res.Stdout, ctxName)
		AssertContains(t, res.Stdout, "Cluster check succeeded!")
		AssertContains(t, res.Stdout, "Kubernetes version")
		AssertContains(t, res.Stdout, "[Summary]")
		AssertContains(t, res.Stdout, "Namespace")
		AssertContains(t, res.Stdout, "Node")
		AssertContains(t, res.Stdout, "Pod")
	})

	t.Run("KUBECM_DISABLE_K8S_MORE_INFO suppresses summary", func(t *testing.T) {
		res := MustSucceed(t, RunWithEnv(t, map[string]string{
			"KUBECONFIG":                   kubeconfig,
			"KUBECM_DISABLE_K8S_MORE_INFO": "1",
		}, "list"))
		AssertContains(t, res.Stdout, "Cluster check succeeded!")
		AssertNotContains(t, res.Stdout, "[Summary]")
	})
}

func TestKindNamespaceCommand(t *testing.T) {
	kubeconfig, ctxName := isolatedKindKubeconfig(t)

	t.Run("switch to kube-system and back to default", func(t *testing.T) {
		MustSucceed(t, RunWithKubeconfig(t, kubeconfig, "ns", "kube-system"))
		cfg := LoadKubeconfig(t, kubeconfig)
		if got := cfg.Contexts[ctxName].Namespace; got != "kube-system" {
			t.Fatalf("context %q namespace = %q, want %q", ctxName, got, "kube-system")
		}

		MustSucceed(t, RunWithKubeconfig(t, kubeconfig, "namespace", "default"))
		cfg = LoadKubeconfig(t, kubeconfig)
		if got := cfg.Contexts[ctxName].Namespace; got != "default" {
			t.Fatalf("context %q namespace = %q, want %q", ctxName, got, "default")
		}
	})

	t.Run("nonexistent namespace fails without mutating kubeconfig", func(t *testing.T) {
		MustFail(t, RunWithKubeconfig(t, kubeconfig, "ns", "nonexistent-kubecm-e2e-ns"))
		cfg := LoadKubeconfig(t, kubeconfig)
		if got := cfg.Contexts[ctxName].Namespace; got != "default" {
			t.Errorf("context %q namespace mutated to %q after failed ns switch", ctxName, got)
		}
	})
}

func TestKindCreateCommand(t *testing.T) {
	kubeconfig, ctxName := isolatedKindKubeconfig(t)
	userName := fmt.Sprintf("kubecm-e2e-%d", time.Now().UnixNano())
	roleName := "view"
	namespace := "default"
	workDir := t.TempDir()

	t.Cleanup(func() {
		if out, err := runKubectl(t, kubeconfig, "delete", "certificatesigningrequests.certificates.k8s.io", userName, "--ignore-not-found"); err != nil {
			t.Errorf("cleanup CSR %s: %v\n%s", userName, err, out)
		}
		if out, err := runKubectl(t, kubeconfig, "delete", "rolebinding", fmt.Sprintf("%s-%s", userName, roleName), "-n", namespace, "--ignore-not-found"); err != nil {
			t.Errorf("cleanup RoleBinding %s-%s: %v\n%s", userName, roleName, err, out)
		}
	})

	res := MustSucceed(t, Run(t, RunOptions{
		Env:     map[string]string{"KUBECONFIG": kubeconfig},
		WorkDir: workDir,
		Timeout: 60 * time.Second,
	}, "create",
		"--user", userName,
		"--namespace", namespace,
		"--cluster-role", roleName,
		"--context-name", ctxName,
		"--print-clean-up",
	))

	AssertContains(t, res.Stdout, "CSR: "+userName+" create success")
	AssertContains(t, res.Stdout, "has been approved")
	AssertContains(t, res.Stdout, "kubectl delete certificatesigningrequests.certificates.k8s.io "+userName)

	generatedPath := filepath.Join(workDir, userName+"-kubeconfig.yaml")
	genCfg := LoadKubeconfig(t, generatedPath)
	AssertCurrentContext(t, genCfg, userName)
	AssertContexts(t, genCfg, userName)

	auth := genCfg.AuthInfos[userName]
	if auth == nil || len(auth.ClientCertificateData) == 0 || len(auth.ClientKeyData) == 0 {
		t.Fatalf("generated kubeconfig missing signed client certificate or private key")
	}

	canGetPods, err := runKubectl(t, generatedPath, "auth", "can-i", "get", "pods", "-n", namespace)
	if err != nil || strings.TrimSpace(canGetPods) != "yes" {
		t.Fatalf("expected generated user to have get pods permission: err=%v, out=%q", err, canGetPods)
	}

	canDeletePods, _ := runKubectl(t, generatedPath, "auth", "can-i", "delete", "pods", "-n", namespace)
	if strings.TrimSpace(canDeletePods) != "no" {
		t.Errorf("expected view role to forbid deleting pods, got %q", canDeletePods)
	}

	if out, err := runKubectl(t, generatedPath, "get", "pods", "-n", namespace); err != nil {
		t.Fatalf("kubectl get pods failed with generated kubeconfig: %v\n%s", err, out)
	}
}

func TestKindKubeconfigWorkflowWithKubectl(t *testing.T) {
	srcA, origCtx := isolatedKindKubeconfig(t)
	srcB, _ := isolatedKindKubeconfig(t)

	// Rename context in second copy so we can verify merge -> switch -> export end-to-end.
	MustSucceed(t, RunWithKubeconfig(t, srcB, "rename", origCtx, "kind-secondary", "--silence-table"))

	mergedPath := filepath.Join(t.TempDir(), "merged.yaml")
	MustSucceed(t, Run(t, RunOptions{}, "merge", "-y", srcA, srcB, "--config", mergedPath))

	mergedCfg := LoadKubeconfig(t, mergedPath)
	AssertContexts(t, mergedCfg, origCtx, "kind-secondary")

	MustSucceed(t, RunWithKubeconfig(t, mergedPath, "switch", "kind-secondary"))
	AssertCurrentContext(t, LoadKubeconfig(t, mergedPath), "kind-secondary")

	exportedPath := filepath.Join(t.TempDir(), "exported.yaml")
	MustSucceed(t, RunWithKubeconfig(t, mergedPath, "export", "-f", exportedPath, "kind-secondary"))

	exportedCfg := LoadKubeconfig(t, exportedPath)
	AssertContexts(t, exportedCfg, "kind-secondary")
	AssertCurrentContext(t, exportedCfg, "kind-secondary")

	nsOut, err := runKubectl(t, exportedPath, "get", "namespaces")
	if err != nil {
		t.Fatalf("kubectl get namespaces failed with exported kubeconfig: %v\n%s", err, nsOut)
	}
	AssertContains(t, nsOut, "kube-system")
	AssertContains(t, nsOut, "default")
}
