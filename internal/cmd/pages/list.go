package pages

import "github.com/spf13/cobra"

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all Facebook Pages you can administer",
	RunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func init() {
	// will be registered in NewPagesCmd in Plan 02
}
