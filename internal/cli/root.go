package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spideynolove/fbcli/internal/config"
	cmdauth "github.com/spideynolove/fbcli/internal/cmd/auth"
	cmdpages "github.com/spideynolove/fbcli/internal/cmd/pages"
	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "none"
)

var RootCmd = &cobra.Command{
	Use:     "fb",
	Short:   "Facebook Pages CLI",
	Long:    "A Go-based, JSON-first, agent-safe CLI for managing Facebook Pages via the Meta Graph/Pages API.",
	Version: Version,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.OutOrStdout(), "fbcli version %s (commit: %s)\n", Version, Commit)
		return nil
	},
}

func init() {
	cobra.EnableTraverseRunHooks = true

	RegisterGlobalFlags(RootCmd)

	RootCmd.Version = Version
	RootCmd.SetVersionTemplate("fbcli version {{.Version}} (commit: " + Commit + ")\n")

	RootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "version" || cmd.Name() == "help" || cmd.Name() == "__complete" {
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		ResolveFlags(cmd, cfg)

		ctx := NewContext()
		ctx.Config = cfg
		cmd.SetContext(context.WithValue(cmd.Context(), ctxKey{}, ctx))

		return nil
	}

	RootCmd.AddCommand(versionCmd)
	RootCmd.AddCommand(cmdauth.NewAuthCmd())
	RootCmd.AddCommand(cmdpages.NewPagesCmd())
}

func Execute() error {
	RootCmd.SetOut(os.Stdout)
	RootCmd.SetErr(os.Stderr)
	return RootCmd.Execute()
}

func SetVersion(v, c string) {
	Version = v
	Commit = c
}

func SetOutput(w io.Writer) {
	RootCmd.SetOut(w)
}
