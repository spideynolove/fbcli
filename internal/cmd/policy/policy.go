package policy

import (
	"github.com/spf13/cobra"
)

func NewPolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Manage command policies",
	}
	return cmd
}

func ShowPolicy(cmd *cobra.Command) error {
	return nil
}

func AllowCommand(cmd *cobra.Command, command string) error {
	return nil
}

func DenyCommand(cmd *cobra.Command, command string) error {
	return nil
}
