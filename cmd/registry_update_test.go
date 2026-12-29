package cmd

import (
	"strings"
	"testing"
)

func TestRegistryUpdateCommandInit(t *testing.T) {
	c := &RegistryUpdateCommand{}
	c.Init()

	cobraCmd := c.CobraCmd()
	if cobraCmd == nil {
		t.Fatal("CobraCmd() returned nil after Init()")
	}

	if cobraCmd.Use != "update <name>" {
		t.Errorf("Use = %q, want %q", cobraCmd.Use, "update <name>")
	}

	if !strings.Contains(cobraCmd.Long, "kubecm registry sync <name>") {
		t.Errorf("Long = %q, want it to clarify running 'kubecm registry sync <name>'", cobraCmd.Long)
	}
	if strings.Contains(cobraCmd.Long, "re-sync") {
		t.Errorf("Long = %q, should not claim to auto re-sync", cobraCmd.Long)
	}

	if !strings.Contains(cobraCmd.Example, "# Change branch\n") {
		t.Errorf("Example = %q, want '# Change branch' comment", cobraCmd.Example)
	}
	if strings.Contains(cobraCmd.Example, "Change branch and sync") {
		t.Errorf("Example = %q, should not claim update also syncs", cobraCmd.Example)
	}

	for _, name := range []string{"role", "ref", "var"} {
		if cobraCmd.Flags().Lookup(name) == nil {
			t.Errorf("expected flag --%s to be registered", name)
		}
	}
	if cobraCmd.Flags().Lookup("sync") != nil {
		t.Error("unexpected --sync flag registered on update command")
	}
}
