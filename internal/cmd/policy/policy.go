package policy

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
)

func NewPolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Manage CLI policy settings",
	}
	cmd.AddCommand(newShowCmd())
	cmd.AddCommand(newAllowCmd())
	cmd.AddCommand(newDenyCmd())
	return cmd
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Display current policy settings",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			if cfg == nil {
				cfg = config.Default()
			}
			return runShowCommand(cfg, cmd.OutOrStdout(), cfg.OutputFormat)
		},
	}
}

func newAllowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "allow <command>",
		Short: "Add a command to the allowlist",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			if cfg == nil {
				cfg = config.Default()
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("getting home directory: %w", err)
			}
			if err := runAllowCommand(cfg, args[0], home); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Added %q to allowlist\n", args[0])
			return nil
		},
	}
}

func newDenyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "deny <command>",
		Short: "Remove a command from the allowlist",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			if cfg == nil {
				cfg = config.Default()
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("getting home directory: %w", err)
			}
			if err := runDenyCommand(cfg, args[0], home); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Removed %q from allowlist\n", args[0])
			return nil
		},
	}
}

func runShowCommand(cfg *config.Config, w io.Writer, outputFmt string) error {
	if outputFmt == "json" {
		policy := struct {
			Readonly  bool     `json:"readonly"`
			Allowlist []string `json:"allowlist"`
		}{
			Readonly:  cfg.Readonly,
			Allowlist: cfg.Allowlist,
		}
		data, err := json.MarshalIndent(policy, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling policy: %w", err)
		}
		_, err = w.Write(data)
		return err
	}

	readonly := "disabled"
	if cfg.Readonly {
		readonly = "enabled"
	}
	fmt.Fprintf(w, "readonly: %s\n", readonly)

	if len(cfg.Allowlist) == 0 {
		fmt.Fprintln(w, "allowlist: none")
	} else {
		fmt.Fprintf(w, "allowlist: %v\n", cfg.Allowlist)
	}
	return nil
}

func runAllowCommand(cfg *config.Config, command string, configDir string) error {
	for _, entry := range cfg.Allowlist {
		if entry == command {
			return nil
		}
	}
	cfg.Allowlist = append(cfg.Allowlist, command)
	return saveConfig(cfg, configDir)
}

func runDenyCommand(cfg *config.Config, command string, configDir string) error {
	for i, entry := range cfg.Allowlist {
		if entry == command {
			cfg.Allowlist = append(cfg.Allowlist[:i], cfg.Allowlist[i+1:]...)
			break
		}
	}
	return saveConfig(cfg, configDir)
}

func saveConfig(cfg *config.Config, baseDir string) error {
	configDir := filepath.Join(baseDir, ".fbcli")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	configPath := filepath.Join(configDir, "config.json")
	return os.WriteFile(configPath, data, 0600)
}
