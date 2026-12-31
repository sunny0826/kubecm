package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	kubecmVersion "github.com/sunny0826/kubecm/version"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func Test_updateFile(t *testing.T) {
	temp, err := os.CreateTemp("", "")
	if err != nil {
		return
	}
	defer os.Remove(temp.Name())
	type args struct {
		cxt  string
		path string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			name: "test",
			args: args{
				cxt:  "test",
				path: temp.Name(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := updateFile(tt.args.cxt, tt.args.path); (err != nil) != tt.wantErr {
				t.Errorf("updateFile() error = %v, wantErr %v", err, tt.wantErr)
			}
			file, err := os.ReadFile(tt.args.path)
			if err != nil {
				t.Errorf("updateFile() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(file) != tt.args.cxt {
				t.Errorf("updateFile() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_writeAppendKeepsLastLine(t *testing.T) {
	for name, tt := range map[string]struct{ before, want string }{
		"empty file":          {"", "source x\n"},
		"with newline":        {"export A=1\n", "export A=1\nsource x\n"},
		"without newline":     {"export A=1", "export A=1\nsource x\n"},
		"CRLF":                {"export A=1\r\n", "export A=1\r\nsource x\n"},
		"unicode, no newline": {"# caf\u00e9", "# caf\u00e9\nsource x\n"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".zshrc")
			require.NoError(t, os.WriteFile(path, []byte(tt.before), 0o644))
			require.NoError(t, writeAppend("source x", path))
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func Test_writeAppend(t *testing.T) {
	bashFile, _ := os.CreateTemp("", ".bash")
	defer os.Remove(bashFile.Name())
	type args struct {
		context string
		path    string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			name: "test",
			args: args{
				context: "test",
				path:    bashFile.Name(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := writeAppend(tt.args.context, tt.args.path); (err != nil) != tt.wantErr {
				t.Errorf("writeAppend() error = %v, wantErr %v", err, tt.wantErr)
			}
			file, err := os.ReadFile(tt.args.path)
			if err != nil {
				t.Errorf("writeAppend() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(file) != tt.args.context+"\n" {
				t.Errorf("writeAppend() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunAliasWithHomeEmptyKubeconfigDoesNotModifyFiles(t *testing.T) {
	oldCfgFile, oldGoOs := cfgFile, kubecmVersion.GoOs
	t.Cleanup(func() {
		cfgFile, kubecmVersion.GoOs = oldCfgFile, oldGoOs
	})
	kubecmVersion.GoOs = runtime.GOOS
	sep := string(os.PathListSeparator)
	cfgFile = sep + sep

	al := &AliasCommand{}
	al.Init()
	require.NoError(t, al.command.Flags().Set("out", "zsh"))

	home := t.TempDir()
	aliasFile := filepath.Join(home, ".kubecm")
	profile := filepath.Join(home, ".zshrc")
	require.NoError(t, os.WriteFile(aliasFile, []byte("existing aliases\n"), 0644))
	require.NoError(t, os.WriteFile(profile, []byte("# profile\n"), 0644))

	err := al.runAliasWithHome(home)
	require.ErrorIs(t, err, errNoKubeconfigFiles)

	gotAlias, err := os.ReadFile(aliasFile)
	require.NoError(t, err)
	assert.Equal(t, "existing aliases\n", string(gotAlias))
	gotProfile, err := os.ReadFile(profile)
	require.NoError(t, err)
	assert.Equal(t, "# profile\n", string(gotProfile))
}

func TestRunAliasWithHomeKeepsValidFilesInOrder(t *testing.T) {
	oldCfgFile, oldGoOs := cfgFile, kubecmVersion.GoOs
	t.Cleanup(func() {
		cfgFile, kubecmVersion.GoOs = oldCfgFile, oldGoOs
	})
	kubecmVersion.GoOs = runtime.GOOS

	dir := t.TempDir()
	first := filepath.Join(dir, "first.yaml")
	second := filepath.Join(dir, "second.yaml")
	for _, tc := range []struct {
		path    string
		context string
	}{
		{first, "alpha"},
		{second, "beta"},
	} {
		config := clientcmdapi.NewConfig()
		config.Clusters["cluster"] = &clientcmdapi.Cluster{Server: "https://127.0.0.1:1"}
		config.AuthInfos["user"] = &clientcmdapi.AuthInfo{Token: "token"}
		config.Contexts[tc.context] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "user"}
		require.NoError(t, clientcmd.WriteToFile(*config, tc.path))
	}
	sep := string(os.PathListSeparator)
	cfgFile = sep + first + sep + sep + second + sep

	al := &AliasCommand{}
	al.Init()
	require.NoError(t, al.command.Flags().Set("out", "zsh"))
	home := t.TempDir()
	profile := filepath.Join(home, ".zshrc")
	require.NoError(t, os.WriteFile(profile, []byte("# profile\n"), 0644))

	require.NoError(t, al.runAliasWithHome(home))

	content, err := os.ReadFile(filepath.Join(home, ".kubecm"))
	require.NoError(t, err)
	text := string(content)
	alpha := strings.Index(text, "alias k-alpha='kubectl --context alpha'")
	beta := strings.Index(text, "alias k-beta='kubectl --context beta'")
	assert.GreaterOrEqual(t, alpha, 0)
	assert.Greater(t, beta, alpha, "aliases should follow KUBECONFIG order")
	gotProfile, err := os.ReadFile(profile)
	require.NoError(t, err)
	assert.Contains(t, string(gotProfile), SourceCmd)
}
