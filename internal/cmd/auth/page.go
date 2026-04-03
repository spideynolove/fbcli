package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
)

var pageCmd = &cobra.Command{
	Use:   "page",
	Short: "Manage Page access",
}

var pageListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List accessible Pages",
	Aliases: []string{"ls"},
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

		appID, appSecret, err := resolveAppCreds("", "")
		if err != nil {
			return err
		}

		return runPageListCommand(cmd.Context(), store, account, appID, appSecret, "", cfg.OutputFormat, cmd.OutOrStdout())
	},
}

var pageUseCmd = &cobra.Command{
	Use:   "use",
	Short: "Set default Page for commands",
	Args:  cobra.ExactArgs(1),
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

		home, _ := os.UserHomeDir()
		cfgPath := filepath.Join(home, ".fbcli", "config.json")

		return runPageUseCommand(store, account, args[0], cfgPath, cmd.OutOrStdout())
	},
}

func runPageListCommand(ctx context.Context, store keyring.Store, account, appID, appSecret, pagesEndpoint, outputFmt string, out io.Writer) error {
	_, err := store.GetUserToken(account)
	if err != nil {
		return fmt.Errorf("not authenticated")
	}

	oauthCfg := auth.NewOAuthFlowConfig(appID, appSecret, []string{}, store)
	if pagesEndpoint != "" {
		oauthCfg.PagesEndpoint = pagesEndpoint
	}

	pages, err := oauthCfg.FetchAndStorePages(ctx, account)
	if err != nil {
		return err
	}

	if outputFmt == "json" {
		enc := json.NewEncoder(out)
		return enc.Encode(pages)
	}

	if len(pages) == 0 {
		fmt.Fprintln(out, "No Pages found. Ensure your Facebook App has pages_show_list permission.")
		return nil
	}

	fmt.Fprintf(out, "%-20s %-30s %-15s %s\n", "ID", "NAME", "CATEGORY", "TASKS")
	for _, p := range pages {
		tasks := strings.Join(p.Tasks, ", ")
		fmt.Fprintf(out, "%-20s %-30s %-15s %s\n", p.ID, p.Name, p.Category, tasks)
	}

	return nil
}

func runPageUseCommand(store keyring.Store, account, pageID, cfgPath string, out io.Writer) error {
	_, err := store.GetPageToken(account, pageID)
	if err != nil {
		return fmt.Errorf("page '%s' not found. Run 'fb auth page list' to see available Pages.", pageID)
	}

	cfgDir := filepath.Dir(cfgPath)
	os.MkdirAll(cfgDir, 0755)

	existing := map[string]interface{}{}
	data, err := os.ReadFile(cfgPath)
	if err == nil && len(data) > 0 {
		json.Unmarshal(data, &existing)
	}
	existing["default_page"] = pageID

	updated, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}

	if err := os.WriteFile(cfgPath, updated, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	fmt.Fprintf(out, "Default page set to %s\n", pageID)
	return nil
}

func init() {
	pageCmd.AddCommand(pageListCmd, pageUseCmd)
	authCmd.AddCommand(pageCmd)
}
