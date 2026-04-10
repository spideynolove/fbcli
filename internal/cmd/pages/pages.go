package pages

import "github.com/spf13/cobra"

func NewPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pages",
		Short: "Manage Facebook Pages",
	}
	return cmd
}
