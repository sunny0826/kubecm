package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
)

// TestMergeCommand tests the 'kubecm merge' command
func TestMergeCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	tests := []struct {
		name         string
		configs      []string // config names with their contexts
		outputFile   string
		wantContexts []string
		wantErr      bool
	}{
		{
			name:         "merge two kubeconfigs",
			configs:      []string{"config1:ctx1", "config2:ctx2"},
			outputFile:   "merged.yaml",
			wantContexts: []string{"ctx1", "ctx2"},
			wantErr:      false,
		},
		{
			name:         "merge three kubeconfigs",
			configs:      []string{"config1:ctx1", "config2:ctx2", "config3:ctx3"},
			outputFile:   "merged-three.yaml",
			wantContexts: []string{"ctx1", "ctx2", "ctx3"},
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Create test kubeconfigs
			var configPaths []string
			for _, cfg := range tt.configs {
				parts := strings.Split(cfg, ":")
				configName := parts[0]
				contextName := parts[1]

				configPath := CreateTestKubeconfig(t, configName,
					"cluster-"+contextName, contextName)
				configPaths = append(configPaths, configPath)
			}

			// Prepare output path
			outputPath := tmpDir + "/" + tt.outputFile

			// Build merge command arguments
			args := []string{"merge", "-y"}
			args = append(args, configPaths...)
			args = append(args, "--config", outputPath)

			// Run kubecm merge
			output, err := RunKubecm(t, args...)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v, output: %s", err, output)
			}

			// Verify the merged config contains all expected contexts
			if !tt.wantErr {
				// Check if output file exists
				if _, err := os.Stat(outputPath); os.IsNotExist(err) {
					t.Errorf("Merged config file not created at: %s", outputPath)
					return
				}

				// List contexts from merged config
				listOutput, err := RunKubecmWithEnv(t,
					map[string]string{"KUBECONFIG": outputPath}, "list")
				if err != nil {
					t.Errorf("Failed to list contexts from merged config: %v", err)
				}

				// Verify all expected contexts are present
				for _, expectedCtx := range tt.wantContexts {
					if !strings.Contains(listOutput, expectedCtx) {
						t.Errorf("Expected context %s not found in merged config: %s",
							expectedCtx, listOutput)
					}
				}
			}
		})
	}
}

// TestRelativeCertificatePaths tests that contexts still point at their
// certificates after 'add', 'merge' and 'export' put them in another directory
func TestRelativeCertificatePaths(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	source := filepath.Join(t.TempDir(), "team.yaml")
	content := `apiVersion: v1
kind: Config
current-context: team
clusters:
- name: team
  cluster:
    server: https://team.example.com:6443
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
	if err := os.WriteFile(source, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to write kubeconfig: %v", err)
	}

	tests := []struct {
		name string
		args func(target string) []string
	}{
		{"add", func(target string) []string { return []string{"add", "-c", "-f", source, "--config", target} }},
		{"merge", func(target string) []string { return []string{"merge", "-y", source, "--config", target} }},
		{"export", func(target string) []string { return []string{"export", "-f", target, "team", "--config", source} }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := CreateTestKubeconfig(t, "config", "other", "other")
			if output, err := RunKubecm(t, tt.args(target)...); err != nil {
				t.Fatalf("Unexpected error: %v, output: %s", err, output)
			}
			got, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", target, err)
			}
			for key, file := range map[string]string{
				"certificate-authority": "ca.crt",
				"client-certificate":    "pki/dev.crt",
				"client-key":            "pki/dev.key",
			} {
				want := key + ": " + filepath.Join(filepath.Dir(source), file) + "\n"
				if !strings.Contains(string(got), want) {
					t.Errorf("Expected %q in:\n%s", want, got)
				}
			}
		})
	}

	t.Run("export same directory stays portable", func(t *testing.T) {
		dir := t.TempDir()
		bundle := filepath.Join(dir, "bundle")
		if err := os.Mkdir(bundle, 0700); err != nil {
			t.Fatal(err)
		}
		source := filepath.Join(bundle, "source.yaml")
		if err := os.WriteFile(source, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		const ca = "test CA"
		if err := os.WriteFile(filepath.Join(bundle, "ca.crt"), []byte(ca), 0600); err != nil {
			t.Fatal(err)
		}
		if output, err := RunKubecm(t, "export", "-f", filepath.Join(bundle, "exported.yaml"), "team", "--config", source); err != nil {
			t.Fatalf("Unexpected error: %v, output: %s", err, output)
		}

		moved := filepath.Join(dir, "moved")
		if err := os.Rename(bundle, moved); err != nil {
			t.Fatal(err)
		}
		config, err := clientcmd.LoadFromFile(filepath.Join(moved, "exported.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if err := clientcmd.ResolveLocalPaths(config); err != nil {
			t.Fatal(err)
		}
		cluster := config.Clusters["team"]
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

// TestRenameCommand tests the 'kubecm rename' command
func TestRenameCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	tests := []struct {
		name     string
		contexts []string
		oldName  string
		newName  string
		wantErr  bool
	}{
		{
			name:     "rename existing context",
			contexts: []string{"old-context", "other-context"},
			oldName:  "old-context",
			newName:  "new-context",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test kubeconfig with multiple contexts
			testConfig := CreateMultiContextKubeconfig(t, "test.yaml", tt.contexts)

			// Run kubecm rename
			output, err := RunKubecmWithEnv(t, map[string]string{"KUBECONFIG": testConfig},
				"rename", tt.oldName, tt.newName)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v, output: %s", err, output)
			}

			// Verify the context was renamed
			if !tt.wantErr {
				listOutput, err := RunKubecmWithEnv(t, map[string]string{"KUBECONFIG": testConfig}, "list")
				if err != nil {
					t.Errorf("Failed to list contexts after rename: %v", err)
				}

				// Old name should not exist
				if strings.Contains(listOutput, tt.oldName) {
					t.Errorf("Old context name %s still found after rename: %s", tt.oldName, listOutput)
				}

				// New name should exist
				if !strings.Contains(listOutput, tt.newName) {
					t.Errorf("New context name %s not found after rename: %s", tt.newName, listOutput)
				}
			}
		})
	}
}

// TestNamespaceCommand tests the 'kubecm namespace' command
// Note: This test requires connection to a real cluster, so it's skipped in basic e2e tests
func TestNamespaceCommand(t *testing.T) {
	t.Skip("Namespace command requires connection to real Kubernetes cluster - skipped in basic e2e tests")

	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	tests := []struct {
		name      string
		contexts  []string
		namespace string
		wantErr   bool
	}{
		{
			name:      "set namespace for current context",
			contexts:  []string{"test-context"},
			namespace: "kube-system",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test kubeconfig
			testConfig := CreateMultiContextKubeconfig(t, "test.yaml", tt.contexts)

			// Run kubecm namespace
			output, err := RunKubecmWithEnv(t, map[string]string{"KUBECONFIG": testConfig},
				"namespace", tt.namespace)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v, output: %s", err, output)
			}
		})
	}
}

// TestClearCommand tests the 'kubecm clear' command
// Note: Clear command removes lapsed contexts/clusters which requires validation against real clusters
func TestClearCommand(t *testing.T) {
	t.Skip("Clear command validates against real clusters - skipped in basic e2e tests")

	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	tests := []struct {
		name     string
		contexts []string
		wantErr  bool
	}{
		{
			name:     "clear all contexts",
			contexts: []string{"context-1", "context-2", "context-3"},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test kubeconfig with multiple contexts
			testConfig := CreateMultiContextKubeconfig(t, "test.yaml", tt.contexts)

			// Run kubecm clear (passes file path as argument to avoid interactive prompt)
			output, err := RunKubecmWithEnv(t, map[string]string{"KUBECONFIG": testConfig},
				"clear", testConfig)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v, output: %s", err, output)
			}
		})
	}
}
