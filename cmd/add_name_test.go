package cmd

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func TestAddCommandContextNaming(t *testing.T) {
	const originalName = "kubernetes-admin@kubernetes"
	tests := []struct {
		name     string
		args     []string
		multiple bool
		want     []string
	}{
		{
			name: "override name",
			args: []string{"--context-name", "dev-85"},
			want: []string{"dev-85"},
		},
		{
			name: "override ignores prefix and template",
			args: []string{"--context-name", "dev-85", "--context-prefix", "ignored", "--context-template", "invalid"},
			want: []string{"dev-85"},
		},
		{
			name: "override preserves trailing hyphen",
			args: []string{"--context-name", "dev-85-"},
			want: []string{"dev-85-"},
		},
		{
			name:     "override disambiguates multiple contexts",
			args:     []string{"--context-name", "dev-85"},
			multiple: true,
			want:     []string{"dev-85", "dev-85-2"},
		},
		{
			name: "filter uses overridden name",
			args: []string{"--context-name", "dev-85", "--context", "dev-85"},
			want: []string{"dev-85"},
		},
		{
			name: "default preserves original name",
			want: []string{originalName},
		},
		{
			name: "empty template preserves original name",
			args: []string{"--context-template="},
			want: []string{originalName},
		},
		{
			name: "prefix with empty template",
			args: []string{"--context-prefix", "dev-85", "--context-template="},
			want: []string{"dev-85-" + originalName},
		},
		{
			name: "prefix with custom template",
			args: []string{"--context-prefix", "dev-85", "--context-template", "cluster,user"},
			want: []string{"dev-85-kubernetes-kubernetes-admin"},
		},
	}

	for _, source := range []string{"file", "stdin"} {
		for _, tt := range tests {
			t.Run(source+"/"+tt.name, func(t *testing.T) {
				oldCfgFile, oldSilenceTable, oldCfgCreate := cfgFile, silenceTable, cfgCreate
				t.Cleanup(func() {
					cfgFile, silenceTable, cfgCreate = oldCfgFile, oldSilenceTable, oldCfgCreate
				})
				cfgFile = filepath.Join(t.TempDir(), "target.yaml")
				silenceTable, cfgCreate = true, false
				require.NoError(t, clientcmd.WriteToFile(*clientcmdapi.NewConfig(), cfgFile))

				input := clientcmdapi.NewConfig()
				input.Clusters["kubernetes"] = &clientcmdapi.Cluster{Server: "https://example.invalid:6443"}
				input.AuthInfos["kubernetes-admin"] = &clientcmdapi.AuthInfo{}
				input.Contexts[originalName] = &clientcmdapi.Context{
					Cluster: "kubernetes", AuthInfo: "kubernetes-admin", Namespace: "default",
				}
				input.CurrentContext = originalName
				if tt.multiple {
					input.Contexts["second"] = &clientcmdapi.Context{
						Cluster: "kubernetes", AuthInfo: "kubernetes-admin", Namespace: "second",
					}
				}
				inputPath := filepath.Join(t.TempDir(), "input.yaml")
				require.NoError(t, clientcmd.WriteToFile(*input, inputPath))

				fileArg := inputPath
				if source == "stdin" {
					stdin, err := os.Open(inputPath)
					require.NoError(t, err)
					oldStdin := os.Stdin
					os.Stdin = stdin
					t.Cleanup(func() {
						os.Stdin = oldStdin
						require.NoError(t, stdin.Close())
					})
					fileArg = "-"
				}

				command := &AddCommand{}
				command.Init()
				command.command.SetArgs(append([]string{"-c", "-f", fileArg}, tt.args...))
				require.NoError(t, command.command.Execute())

				got, err := clientcmd.LoadFromFile(cfgFile)
				require.NoError(t, err)
				var names, namespaces []string
				for name, ctx := range got.Contexts {
					names = append(names, name)
					namespaces = append(namespaces, ctx.Namespace)
					require.Equal(t, "https://example.invalid:6443", got.Clusters[ctx.Cluster].Server)
					require.Contains(t, got.AuthInfos, ctx.AuthInfo)
				}
				sort.Strings(names)
				require.Equal(t, tt.want, names)
				if tt.multiple {
					require.ElementsMatch(t, []string{"default", "second"}, namespaces)
				} else {
					require.Equal(t, tt.want[0], got.CurrentContext)
				}
			})
		}
	}
}

// `kubectl config delete-context` keeps the cluster and the user of the context
func TestAddCommandNameOfLeftoverEntry(t *testing.T) {
	kubeconfig := func(server, token string) *clientcmdapi.Config {
		config := clientcmdapi.NewConfig()
		config.Clusters["kubernetes"] = &clientcmdapi.Cluster{Server: server}
		config.AuthInfos["kubernetes-admin"] = &clientcmdapi.AuthInfo{Token: token}
		return config
	}
	tests := []struct {
		name         string
		leftover     *clientcmdapi.Config
		args         []string
		wantClusters int
		wantUsers    int
	}{
		{"same cluster and user", kubeconfig("https://new.invalid:6443", "new"), nil, 1, 1},
		{"other cluster and user", kubeconfig("https://old.invalid:6443", "old"), nil, 2, 2},
		{"other cluster", kubeconfig("https://old.invalid:6443", "new"), nil, 2, 1},
		{"other user", kubeconfig("https://new.invalid:6443", "old"), nil, 1, 2},
		{"insecure flag", kubeconfig("https://new.invalid:6443", "new"), []string{"--insecure-skip-tls-verify"}, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldCfgFile, oldSilenceTable := cfgFile, silenceTable
			t.Cleanup(func() { cfgFile, silenceTable = oldCfgFile, oldSilenceTable })
			cfgFile, silenceTable = filepath.Join(t.TempDir(), "target.yaml"), true
			require.NoError(t, clientcmd.WriteToFile(*tt.leftover, cfgFile))

			input := kubeconfig("https://new.invalid:6443", "new")
			input.Contexts["new"] = &clientcmdapi.Context{Cluster: "kubernetes", AuthInfo: "kubernetes-admin"}
			inputPath := filepath.Join(t.TempDir(), "input.yaml")
			require.NoError(t, clientcmd.WriteToFile(*input, inputPath))

			command := &AddCommand{}
			command.Init()
			command.command.SetArgs(append([]string{"-c", "-f", inputPath}, tt.args...))
			require.NoError(t, command.command.Execute())

			got, err := clientcmd.LoadFromFile(cfgFile)
			require.NoError(t, err)
			require.Contains(t, got.Contexts, "new")
			ctx := got.Contexts["new"]
			require.Equal(t, "https://new.invalid:6443", got.Clusters[ctx.Cluster].Server)
			require.Equal(t, len(tt.args) > 0, got.Clusters[ctx.Cluster].InsecureSkipTLSVerify)
			require.Equal(t, "new", got.AuthInfos[ctx.AuthInfo].Token)
			require.Equal(t, tt.leftover.Clusters["kubernetes"].Server, got.Clusters["kubernetes"].Server)
			require.Equal(t, tt.leftover.AuthInfos["kubernetes-admin"].Token, got.AuthInfos["kubernetes-admin"].Token)
			require.Len(t, got.Clusters, tt.wantClusters)
			require.Len(t, got.AuthInfos, tt.wantUsers)
		})
	}
}

func TestAddCommandRelativeFileReferences(t *testing.T) {
	const clusterName, userName = "cluster", "user"
	for _, sameDirectory := range []bool{false, true} {
		name := "different directories"
		if sameDirectory {
			name = "same directory"
		}
		t.Run(name, func(t *testing.T) {
			oldCfgFile, oldSilenceTable := cfgFile, silenceTable
			t.Cleanup(func() { cfgFile, silenceTable = oldCfgFile, oldSilenceTable })
			targetDir, inputDir := t.TempDir(), t.TempDir()
			if sameDirectory {
				inputDir = targetDir
			}
			cfgFile, silenceTable = filepath.Join(targetDir, "target.yaml"), true
			leftover := clientcmdapi.NewConfig()
			leftover.Clusters[clusterName] = &clientcmdapi.Cluster{
				Server: "https://cluster.invalid", CertificateAuthority: "ca.pem",
			}
			leftover.AuthInfos[userName] = &clientcmdapi.AuthInfo{TokenFile: "token.txt"}
			require.NoError(t, clientcmd.WriteToFile(*leftover, cfgFile))

			input := leftover.DeepCopy()
			input.Contexts["new"] = &clientcmdapi.Context{Cluster: clusterName, AuthInfo: userName}
			inputFile := filepath.Join(inputDir, "input.yaml")
			require.NoError(t, clientcmd.WriteToFile(*input, inputFile))
			add := &AddCommand{}
			add.Init()
			add.command.SetArgs([]string{"-c", "-f", inputFile})
			require.NoError(t, add.command.Execute())

			rules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: cfgFile}
			got, err := rules.Load()
			require.NoError(t, err)
			ctx := got.Contexts["new"]
			require.NotNil(t, ctx)
			require.Equal(t, filepath.Join(inputDir, "ca.pem"), got.Clusters[ctx.Cluster].CertificateAuthority)
			require.Equal(t, filepath.Join(inputDir, "token.txt"), got.AuthInfos[ctx.AuthInfo].TokenFile)
			require.Equal(t, filepath.Join(targetDir, "ca.pem"), got.Clusters[clusterName].CertificateAuthority)
			require.Equal(t, filepath.Join(targetDir, "token.txt"), got.AuthInfos[userName].TokenFile)
			if sameDirectory {
				require.Equal(t, clusterName, ctx.Cluster)
				require.Equal(t, userName, ctx.AuthInfo)
				require.Len(t, got.Clusters, 1)
				require.Len(t, got.AuthInfos, 1)
			}
			raw, err := clientcmd.LoadFromFile(cfgFile)
			require.NoError(t, err)
			require.Equal(t, "ca.pem", raw.Clusters[clusterName].CertificateAuthority)
			require.Equal(t, "token.txt", raw.AuthInfos[userName].TokenFile)
		})
	}
}

func TestAddCommandPreservesSharedReferences(t *testing.T) {
	oldCfgFile, oldSilenceTable := cfgFile, silenceTable
	t.Cleanup(func() { cfgFile, silenceTable = oldCfgFile, oldSilenceTable })
	cfgFile, silenceTable = filepath.Join(t.TempDir(), "target.yaml"), true
	leftover := clientcmdapi.NewConfig()
	leftover.Clusters["cluster"] = &clientcmdapi.Cluster{Server: "https://old.invalid"}
	leftover.AuthInfos["user"] = &clientcmdapi.AuthInfo{TokenFile: "/old/token.txt"}
	require.NoError(t, clientcmd.WriteToFile(*leftover, cfgFile))

	input := clientcmdapi.NewConfig()
	input.Clusters["cluster"] = &clientcmdapi.Cluster{Server: "https://new.invalid"}
	input.Clusters["other-cluster"] = &clientcmdapi.Cluster{Server: "https://other.invalid"}
	input.AuthInfos["user"] = &clientcmdapi.AuthInfo{TokenFile: "/new/token.txt"}
	input.AuthInfos["other-user"] = &clientcmdapi.AuthInfo{TokenFile: "/other/token.txt"}
	input.Contexts["first"] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "user", Namespace: "first"}
	input.Contexts["second"] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "user", Namespace: "second"}
	input.Contexts["shared-cluster"] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "other-user"}
	input.Contexts["shared-user"] = &clientcmdapi.Context{Cluster: "other-cluster", AuthInfo: "user"}
	inputFile := filepath.Join(t.TempDir(), "input.yaml")
	require.NoError(t, clientcmd.WriteToFile(*input, inputFile))
	add := &AddCommand{}
	add.Init()
	add.command.SetArgs([]string{"-c", "-f", inputFile})
	require.NoError(t, add.command.Execute())

	got, err := clientcmd.LoadFromFile(cfgFile)
	require.NoError(t, err)
	require.Len(t, got.Contexts, 4)
	first, second := got.Contexts["first"], got.Contexts["second"]
	require.Equal(t, first.Cluster, second.Cluster)
	require.Equal(t, first.AuthInfo, second.AuthInfo)
	require.Equal(t, first.Cluster, got.Contexts["shared-cluster"].Cluster)
	require.Equal(t, first.AuthInfo, got.Contexts["shared-user"].AuthInfo)
	require.Equal(t, "other-user", got.Contexts["shared-cluster"].AuthInfo)
	require.Equal(t, "other-cluster", got.Contexts["shared-user"].Cluster)
	require.Len(t, got.Clusters, 3)
	require.Len(t, got.AuthInfos, 3)
	require.Equal(t, "https://new.invalid", got.Clusters[first.Cluster].Server)
	require.Equal(t, "/new/token.txt", got.AuthInfos[first.AuthInfo].TokenFile)
	require.Equal(t, "https://old.invalid", got.Clusters["cluster"].Server)
	require.Equal(t, "/old/token.txt", got.AuthInfos["user"].TokenFile)
}
