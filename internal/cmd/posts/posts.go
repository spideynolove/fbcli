package posts

import "github.com/spf13/cobra"

func NewPostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "posts",
		Short: "Manage Facebook Page posts",
	}
	cmd.AddCommand(createCmd)
	cmd.AddCommand(scheduleCmd)
	cmd.AddCommand(listCmd)
	cmd.AddCommand(getCmd)
	cmd.AddCommand(updateCmd)
	cmd.AddCommand(deleteCmd)
	return cmd
}
