package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"k8s.io/client-go/tools/clientcmd"
)

// AliasCommand alias command struct
type AliasCommand struct {
	BaseCommand
}

// Init AliasCommand
func (al *AliasCommand) Init() {
	al.command = &cobra.Command{
		Use:     "alias",
		Short:   "Generate alias for all contexts",
		Long:    "Generate alias for all contexts",
		Aliases: []string{"al"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return al.runAlias(cmd, args)
		},
		Example: aliasExample(),
	}
	al.command.DisableFlagsInUseLine = true
	al.command.Flags().StringP("out", "o", "", "output to ~/.zshrc or ~/.bash_profile")
	_ = al.command.MarkFlagRequired("out")
	al.AddCommands(&DocsCommand{})
}

// SourceCmd source command
const SourceCmd = "[[ ! -f ~/.kubecm ]] || source ~/.kubecm"

func (al *AliasCommand) runAlias(command *cobra.Command, args []string) error {
	return al.runAliasWithHome(homeDir())
}

func (al *AliasCommand) runAliasWithHome(home string) error {
	files, err := kubeconfigFiles()
	if err != nil {
		return err
	}
	var tmp string

	for _, kubeconfig := range files {
		config, err := clientcmd.LoadFromFile(kubeconfig)
		if err != nil {
			return err
		}

		aliasTemp := `
# %s context: %s
alias %s='kubectl --context %s'`

		for key := range config.Contexts {
			tmp += fmt.Sprintf(aliasTemp, kubeconfig, key, "k-"+key, key)
		}

	}
	allTemp := `
## KubeCm Alias Start%s
## KubeCm Alias End
`

	output, _ := al.command.Flags().GetString("out")
	result := fmt.Sprintf(allTemp, tmp)
	err = updateFile(result, filepath.Join(home, ".kubecm"))
	if err != nil {
		return err
	}
	switch output {
	case "bash":
		err = writeAppend(SourceCmd, filepath.Join(home, ".bash_profile"))
		if err != nil {
			return err
		}
		al.command.Println("「.bash_profile」 write successful!\nPlease enter command `source .bash_profile`")
	case "zsh":
		err = writeAppend(SourceCmd, filepath.Join(home, ".zshrc"))
		if err != nil {
			return err
		}
		al.command.Println("「.zshrc」 write successful!\nPlease enter command `source .zshrc`")
	default:
		al.command.PrintErrln("Parameter error! Please input bash or zsh")
	}

	return nil
}

func updateFile(cxt, path string) error {
	err := os.WriteFile(path, []byte(cxt), 0644)
	if err != nil {
		return err
	}
	return nil
}

func writeAppend(context, path string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	defer f.Close()
	var exist bool
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if ok := strings.EqualFold(SourceCmd, line); ok {
			exist = true
			break
		}
	}
	if !exist {
		info, err := f.Stat()
		if err != nil {
			return err
		}
		// Without a final newline the new line would be joined to the last one.
		if size := info.Size(); size > 0 {
			last := make([]byte, 1)
			if _, err := f.ReadAt(last, size-1); err != nil {
				return err
			}
			if last[0] != '\n' {
				context = "\n" + context
			}
		}
		write := bufio.NewWriter(f)
		_, _ = write.WriteString(context + "\n")
		err = write.Flush()
		if err != nil {
			return err
		}
	}
	return nil
}

func aliasExample() string {
	return `
$ kubecm alias -o zsh
# add context to ~/.zshrc
$ kubecm alias -o bash
# add context to ~/.bash_profile
`
}
