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

	for _, text := range []string{"role and variable changes", "does not switch branches"} {
		if !strings.Contains(cobraCmd.Long, text) {
			t.Errorf("help must explain %q; got %q", text, cobraCmd.Long)
		}
	}
	if strings.Contains(cobraCmd.Long, "<name>") {
		t.Errorf("raw <name> is parsed as HTML in the generated CLI synopsis: %q", cobraCmd.Long)
	}
	if !strings.Contains(cobraCmd.Example, "\nkubecm registry sync rubix\n") {
		t.Errorf("examples must show sync with an explicit registry name; got %q", cobraCmd.Example)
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
