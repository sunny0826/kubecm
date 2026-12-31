package cmd

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetFlagsDefaultsToHomeKubeconfigWhenEnvIsEmpty(t *testing.T) {
	oldCfgFile, oldUISize, oldMacNotify, oldSilenceTable, oldCfgCreate := cfgFile, uiSize, macNotify, silenceTable, cfgCreate
	t.Cleanup(func() {
		cfgFile, uiSize, macNotify, silenceTable, cfgCreate = oldCfgFile, oldUISize, oldMacNotify, oldSilenceTable, oldCfgCreate
	})
	t.Setenv("KUBECONFIG", "")

	NewCli()

	assert.Equal(t, filepath.Join(homeDir(), ".kube", "config"), cfgFile)
}
