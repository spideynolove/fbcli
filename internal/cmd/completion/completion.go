package completion

import (
	"fmt"
	"io"

	"github.com/spideynolove/fbcli/internal/cli"
	"github.com/spf13/cobra"
)

func NewCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:       "completion [bash|zsh|fish|powershell]",
		Short:     "Generate shell completion script",
		Long: `To load completions:

Bash:
  $ source <(fb completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ fb completion bash > /etc/bash_completion.d/fb
  # macOS:
  $ fb completion bash > /usr/local/etc/bash_completion.d/fb

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ fb completion zsh > "${fpath[1]}/_fb"

Fish:
  $ fb completion fish > ~/.config/fish/completions/fb.fish

PowerShell:
  PS> fb completion powershell | Out-String | Invoke-Expression
`,
		Args:      cobra.ExactValidArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCompletion(cli.RootCmd, cmd.OutOrStdout(), args[0])
		},
	}
	return cmd
}

func runCompletion(rootCmd *cobra.Command, w io.Writer, shell string) error {
	switch shell {
	case "bash":
		return rootCmd.GenBashCompletionV2(w, true)
	case "zsh":
		return rootCmd.GenZshCompletion(w)
	case "fish":
		return rootCmd.GenFishCompletion(w, true)
	case "powershell":
		return rootCmd.GenPowerShellCompletionWithDesc(w)
	default:
		return fmt.Errorf("unsupported shell %q: valid shells are bash, zsh, fish, powershell", shell)
	}
}
