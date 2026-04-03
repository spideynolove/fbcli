package auth

import (
	"fmt"
	"io"

	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(
			accountFromFlags(cmd),
			cfg.DefaultAccount,
		)

		store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
		if err != nil {
			return fmt.Errorf("creating keyring store: %w", err)
		}

		return runLogoutCommand(store, account, cmd.OutOrStdout())
	},
}

func runLogoutCommand(store keyring.Store, account string, out io.Writer) error {
	accounts, err := store.ListAccounts()
	if err != nil {
		return err
	}

	found := false
	for _, a := range accounts {
		if a == account {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("account '%s' not found", account)
	}

	if err := store.RemoveAccount(account); err != nil {
		return err
	}

	fmt.Fprintf(out, "Logged out account '%s'\n", account)
	return nil
}

func init() {
	authCmd.AddCommand(logoutCmd)
}
