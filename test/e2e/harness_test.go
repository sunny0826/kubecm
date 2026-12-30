package e2e

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

const (
	defaultCmdTimeout = 30 * time.Second
	// defaultOfflineServer fails fast with connection refused instead of waiting
	// on DNS/TCP timeouts during `kubecm list` cluster status checks.
	defaultOfflineServer = "https://127.0.0.1:1"
)

// RunOptions configures a single kubecm invocation.
type RunOptions struct {
	Env     map[string]string
	WorkDir string
	Stdin   string
	Timeout time.Duration
}

// CmdResult captures outputs and exit status from a kubecm command execution.
type CmdResult struct {
	Args     []string
	Stdout   string
	Stderr   string
	Combined string
	ExitCode int
	Err      error
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
}

// Run executes the kubecm binary with isolated environment defaults.
func Run(t *testing.T, opts RunOptions, args ...string) CmdResult {
	t.Helper()

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultCmdTimeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, kubecmBin, args...)
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}
	if opts.Stdin != "" {
		cmd.Stdin = strings.NewReader(opts.Stdin)
	}

	cmd.Env = buildIsolatedEnv(opts.Env, "KUBECONFIG", "KUBECM_HOME", "KUBECM_DISABLE_K8S_MORE_INFO")

	var stdout, stderr bytes.Buffer
	var combined syncBuffer
	cmd.Stdout = io.MultiWriter(&stdout, &combined)
	cmd.Stderr = io.MultiWriter(&stderr, &combined)

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	res := CmdResult{
		Args:     append([]string(nil), args...),
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Combined: combined.String(),
		ExitCode: exitCode,
		Err:      err,
	}

	t.Logf("kubecm %s (exit=%d)\n%s", strings.Join(args, " "), exitCode, res.Combined)
	return res
}

// RunWithKubeconfig executes kubecm with KUBECONFIG pinned to kubeconfigPath.
func RunWithKubeconfig(t *testing.T, kubeconfigPath string, args ...string) CmdResult {
	t.Helper()
	return Run(t, RunOptions{
		Env: map[string]string{"KUBECONFIG": kubeconfigPath},
	}, args...)
}

// RunWithEnv executes kubecm with the specified environment overrides.
func RunWithEnv(t *testing.T, env map[string]string, args ...string) CmdResult {
	t.Helper()
	return Run(t, RunOptions{Env: env}, args...)
}

// MustSucceed fails the test immediately if res returned an error.
func MustSucceed(t *testing.T, res CmdResult) CmdResult {
	t.Helper()
	if res.Err != nil {
		t.Fatalf("kubecm %s failed (exit=%d): %v\noutput:\n%s",
			strings.Join(res.Args, " "), res.ExitCode, res.Err, res.Combined)
	}
	return res
}

// MustFail fails the test immediately if res unexpectedly succeeded.
func MustFail(t *testing.T, res CmdResult) CmdResult {
	t.Helper()
	if res.Err == nil {
		t.Fatalf("kubecm %s unexpectedly succeeded\noutput:\n%s",
			strings.Join(res.Args, " "), res.Combined)
	}
	return res
}

func buildIsolatedEnv(overrides map[string]string, stripKeys ...string) []string {
	normalize := func(k string) string {
		if runtime.GOOS == "windows" {
			return strings.ToUpper(k)
		}
		return k
	}

	skip := make(map[string]struct{}, len(stripKeys)+len(overrides))
	for _, k := range stripKeys {
		skip[normalize(k)] = struct{}{}
	}
	for k := range overrides {
		skip[normalize(k)] = struct{}{}
	}

	base := os.Environ()
	env := make([]string, 0, len(base)+len(overrides))
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, removed := skip[normalize(k)]; removed {
			continue
		}
		env = append(env, entry)
	}

	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		env = append(env, fmt.Sprintf("%s=%s", k, overrides[k]))
	}
	return env
}

// ContextSpec describes one context entry to include in a generated kubeconfig.
type ContextSpec struct {
	Name                     string
	Cluster                  string
	User                     string
	Server                   string
	Token                    string
	Namespace                string
	CertificateAuthorityData []byte
	InsecureSkipTLSVerify    bool
}

// BuildKubeconfig constructs a valid clientcmdapi.Config from context specs.
func BuildKubeconfig(currentContext string, specs ...ContextSpec) *clientcmdapi.Config {
	cfg := clientcmdapi.NewConfig()
	cfg.CurrentContext = currentContext

	for i, s := range specs {
		clusterName := s.Cluster
		if clusterName == "" {
			clusterName = fmt.Sprintf("cluster-%d", i)
		}
		userName := s.User
		if userName == "" {
			userName = fmt.Sprintf("user-%d", i)
		}
		server := s.Server
		if server == "" {
			server = defaultOfflineServer
		}
		token := s.Token
		if token == "" {
			token = fmt.Sprintf("token-%s", userName)
		}

		if _, exists := cfg.Clusters[clusterName]; !exists {
			cfg.Clusters[clusterName] = &clientcmdapi.Cluster{
				Server:                   server,
				CertificateAuthorityData: s.CertificateAuthorityData,
				InsecureSkipTLSVerify:    s.InsecureSkipTLSVerify,
			}
		}
		if _, exists := cfg.AuthInfos[userName]; !exists {
			cfg.AuthInfos[userName] = &clientcmdapi.AuthInfo{
				Token: token,
			}
		}
		cfg.Contexts[s.Name] = &clientcmdapi.Context{
			Cluster:   clusterName,
			AuthInfo:  userName,
			Namespace: s.Namespace,
		}
	}

	return cfg
}

// WriteKubeconfig persists cfg into dir/filename and returns the file path.
func WriteKubeconfig(t *testing.T, dir, filename string, cfg *clientcmdapi.Config) string {
	t.Helper()
	path := filepath.Join(dir, filename)
	if err := clientcmd.WriteToFile(*cfg, path); err != nil {
		t.Fatalf("write kubeconfig %s: %v", path, err)
	}
	return path
}

// CreateSingleContextKubeconfig writes a kubeconfig with one context into a temp dir.
func CreateSingleContextKubeconfig(t *testing.T, filename, clusterName, userName, contextName string) string {
	t.Helper()
	cfg := BuildKubeconfig(contextName, ContextSpec{
		Name:    contextName,
		Cluster: clusterName,
		User:    userName,
	})
	return WriteKubeconfig(t, t.TempDir(), filename, cfg)
}

// CreateMultiContextKubeconfig writes a kubeconfig with distinct clusters/users per context.
func CreateMultiContextKubeconfig(t *testing.T, filename string, contexts ...string) string {
	t.Helper()
	specs := make([]ContextSpec, 0, len(contexts))
	for i, ctxName := range contexts {
		specs = append(specs, ContextSpec{
			Name:    ctxName,
			Cluster: fmt.Sprintf("cluster-%d", i),
			User:    fmt.Sprintf("user-%d", i),
			Token:   fmt.Sprintf("token-%d", i),
		})
	}
	current := ""
	if len(contexts) > 0 {
		current = contexts[0]
	}
	return WriteKubeconfig(t, t.TempDir(), filename, BuildKubeconfig(current, specs...))
}

// LoadKubeconfig parses and validates a kubeconfig file from disk.
func LoadKubeconfig(t *testing.T, path string) *clientcmdapi.Config {
	t.Helper()
	cfg, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatalf("load kubeconfig %s: %v", path, err)
	}
	return cfg
}

// AssertCurrentContext checks cfg.CurrentContext equals want.
func AssertCurrentContext(t *testing.T, cfg *clientcmdapi.Config, want string) {
	t.Helper()
	if cfg.CurrentContext != want {
		t.Errorf("current-context = %q, want %q", cfg.CurrentContext, want)
	}
}

// AssertContexts checks that cfg.Contexts has the exact set of names in want.
func AssertContexts(t *testing.T, cfg *clientcmdapi.Config, want ...string) {
	t.Helper()
	assertExactKeys(t, "contexts", cfg.Contexts, want)
}

// AssertClusters checks that cfg.Clusters has the exact set of names in want.
func AssertClusters(t *testing.T, cfg *clientcmdapi.Config, want ...string) {
	t.Helper()
	assertExactKeys(t, "clusters", cfg.Clusters, want)
}

// AssertAuthInfos checks that cfg.AuthInfos has the exact set of names in want.
func AssertAuthInfos(t *testing.T, cfg *clientcmdapi.Config, want ...string) {
	t.Helper()
	assertExactKeys(t, "users", cfg.AuthInfos, want)
}

// AssertContextBinding verifies a context's cluster, user, and namespace fields.
func AssertContextBinding(t *testing.T, cfg *clientcmdapi.Config, ctxName, wantCluster, wantUser, wantNamespace string) {
	t.Helper()
	ctx, ok := cfg.Contexts[ctxName]
	if !ok {
		t.Fatalf("context %q not found in kubeconfig", ctxName)
	}
	if ctx.Cluster != wantCluster {
		t.Errorf("context %q cluster = %q, want %q", ctxName, ctx.Cluster, wantCluster)
	}
	if ctx.AuthInfo != wantUser {
		t.Errorf("context %q user = %q, want %q", ctxName, ctx.AuthInfo, wantUser)
	}
	if ctx.Namespace != wantNamespace {
		t.Errorf("context %q namespace = %q, want %q", ctxName, ctx.Namespace, wantNamespace)
	}
}

// AssertContains checks that text includes substr.
func AssertContains(t *testing.T, text, substr string) {
	t.Helper()
	if !strings.Contains(text, substr) {
		t.Errorf("expected output to contain %q, got:\n%s", substr, text)
	}
}

// AssertNotContains checks that text does not include substr.
func AssertNotContains(t *testing.T, text, substr string) {
	t.Helper()
	if strings.Contains(text, substr) {
		t.Errorf("expected output NOT to contain %q, got:\n%s", substr, text)
	}
}

func assertExactKeys[V any](t *testing.T, label string, m map[string]V, want []string) {
	t.Helper()
	got := make([]string, 0, len(m))
	for k := range m {
		got = append(got, k)
	}
	slices.Sort(got)

	expected := append([]string(nil), want...)
	slices.Sort(expected)

	if !slices.Equal(got, expected) {
		t.Errorf("%s = %v, want %v", label, got, expected)
	}
}
