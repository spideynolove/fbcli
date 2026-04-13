package completion

import (
	"github.com/spf13/cobra"
)

func NewCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [shell]",
		Short: "Generate shell completion script",
	}
	return cmd
}

func GenerateCompletion(cmd *cobra.Command, shell string) (string, error) {
	return "", nil
}
