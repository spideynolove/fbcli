package posts

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var isTerminalFunc = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func configFromCmd(cmd *cobra.Command) *config.Config {
	if cfg := config.FromContext(cmd.Context()); cfg != nil {
		return cfg
	}
	return config.Default()
}

func resolveAccount(flagAccount, cfgDefault string) string {
	if flagAccount != "" {
		return flagAccount
	}
	if cfgDefault != "" {
		return cfgDefault
	}
	return "default"
}

func accountFromFlags(cmd *cobra.Command) string {
	val, _ := cmd.Flags().GetString("account")
	return val
}

func outputFromCmd(cmd *cobra.Command) string {
	val, _ := cmd.Flags().GetString("output")
	if val == "" {
		return "table"
	}
	return val
}

func resolvePageID(cmd *cobra.Command, cfg *config.Config) (string, error) {
	pageFlag, _ := cmd.Flags().GetString("page")
	if pageFlag != "" {
		return pageFlag, nil
	}
	if cfg.DefaultPage != "" {
		return cfg.DefaultPage, nil
	}
	return "", fmt.Errorf("no page selected. Use --page or set FB_PAGE")
}

func resolvePageToken(cmd *cobra.Command, account, pageID string) (string, error) {
	cfg := configFromCmd(cmd)
	store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
	if err != nil {
		return "", fmt.Errorf("creating keyring store: %w", err)
	}

	token, err := store.GetPageToken(account, pageID)
	if err == nil {
		return token, nil
	}

	token, err = store.GetUserToken(account)
	if err != nil {
		return "", fmt.Errorf("not authenticated: %w", err)
	}
	return token, nil
}

func checkDryRun(cmd *cobra.Command, payload interface{}) (bool, error) {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	if !dryRun {
		return false, nil
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return false, fmt.Errorf("marshaling dry-run payload: %w", err)
	}

	fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return true, nil
}

func confirmAction(cmd *cobra.Command, action string) error {
	confirmed, _ := cmd.Flags().GetBool("confirm")
	if confirmed {
		return nil
	}

	if !isTerminalFunc() {
		return fmt.Errorf("confirmation required. Use --confirm flag for non-interactive mode")
	}

	fmt.Fprintf(cmd.ErrOrStderr(), "Confirm %s? [y/N]: ", action)
	var response string
	fmt.Scanln(&response)
	if response != "y" && response != "Y" && response != "yes" {
		return fmt.Errorf("action cancelled")
	}

	return nil
}
