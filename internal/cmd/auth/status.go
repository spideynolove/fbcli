package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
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

		outputFmt := cfg.OutputFormat
		return runStatusCommand(cmd.Context(), store, account, "", "", "", outputFmt, cmd.OutOrStdout())
	},
}

func runStatusCommand(ctx context.Context, store keyring.Store, account, appID, appSecret, debugEndpoint, outputFmt string, out io.Writer) error {
	_, err := store.GetUserToken(account)
	if err != nil {
		if err == keyring.ErrKeyNotFound || strings.Contains(err.Error(), "not found") {
			fmt.Fprintln(out, "Not authenticated. Run 'fb auth login' to get started.")
			return nil
		}
		return err
	}

	resolvedAppID := appID
	resolvedAppSecret := appSecret
	if resolvedAppID == "" || resolvedAppSecret == "" {
		resolvedAppID, resolvedAppSecret, err = resolveAppCreds("", "")
		if err != nil {
			fmt.Fprintln(out, "Token exists but cannot verify (missing app credentials)")
			return nil
		}
	}

	oauthCfg := auth.NewOAuthFlowConfig(resolvedAppID, resolvedAppSecret, []string{}, store)
	if debugEndpoint != "" {
		oauthCfg.DebugEndpoint = debugEndpoint
	}

	status, err := oauthCfg.GetTokenStatus(ctx, account)
	if err != nil {
		return err
	}

	if outputFmt == "json" {
		enc := json.NewEncoder(out)
		return enc.Encode(status)
	}

	fmt.Fprintf(out, "Account: %s\n", account)
	if status.IsValid {
		fmt.Fprintf(out, "Status: Valid\n")
	} else {
		fmt.Fprintf(out, "Status: Invalid\n")
	}
	fmt.Fprintf(out, "Scopes: %s\n", strings.Join(status.Scopes, ", "))
	fmt.Fprintf(out, "Expires: %s\n", status.ExpiresAt.Format("2006-01-02"))
	fmt.Fprintf(out, "Expires in: %d days\n", status.ExpiresInDays)
	if status.RequiresRefresh {
		fmt.Fprintln(out, "WARNING: Token expires soon. Run 'fb auth login' to refresh.")
	}

	return nil
}

func init() {
	authCmd.AddCommand(statusCmd)
}
