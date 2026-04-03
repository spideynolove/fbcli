package auth

import (
	"context"
	"fmt"
	"os"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
)

var (
	loginRemote    bool
	loginCode      string
	loginAppID     string
	loginAppSecret string
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
}

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with Facebook",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(
			accountFromFlags(cmd),
			cfg.DefaultAccount,
		)

		appID, appSecret, err := resolveAppCreds(loginAppID, loginAppSecret)
		if err != nil {
			return err
		}

		store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
		if err != nil {
			return fmt.Errorf("creating keyring store: %w", err)
		}

		oauthCfg := auth.NewOAuthFlowConfig(appID, appSecret, []string{
			"pages_manage_posts",
			"pages_read_engagement",
			"pages_read_user_content",
		}, store)

		ctx := context.Background()
		out := cmd.OutOrStdout()

		if loginRemote {
			if loginCode != "" {
				_, err = oauthCfg.ValidateCode(ctx, account, loginCode, "", "https://www.facebook.com/connect/login_success.html")
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "Successfully authenticated as account '%s'\n", account)
			} else {
				_, instructions, err := oauthCfg.RemoteFlow(ctx, account, "https://www.facebook.com/connect/login_success.html")
				if err != nil {
					return err
				}
				fmt.Fprintln(out, instructions)
				return nil
			}
		} else {
			_, err = oauthCfg.BrowserFlow(ctx, account)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Successfully authenticated as account '%s'\n", account)
		}

		pages, err := oauthCfg.FetchAndStorePages(ctx, account)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Discovered %d Page(s)\n", len(pages))
		fmt.Fprintf(cmd.ErrOrStderr(), "Run 'fb auth page list' to see your Pages\n")

		return nil
	},
}

func init() {
	loginCmd.Flags().BoolVar(&loginRemote, "remote", false, "Use manual/remote authentication flow")
	loginCmd.Flags().StringVar(&loginCode, "code", "", "Authorization code for remote flow completion")
	loginCmd.Flags().StringVar(&loginAppID, "app-id", "", "Facebook App ID (or set FB_APP_ID)")
	loginCmd.Flags().StringVar(&loginAppSecret, "app-secret", "", "Facebook App Secret (or set FB_APP_SECRET)")

	authCmd.AddCommand(loginCmd)
}

func NewAuthCmd() *cobra.Command {
	return authCmd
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

func configFromCmd(cmd *cobra.Command) *config.Config {
	cfg := config.Default()
	return cfg
}

func accountFromFlags(cmd *cobra.Command) string {
	val, _ := cmd.Flags().GetString("account")
	return val
}

func resolveAppCreds(flagAppID, flagAppSecret string) (string, string, error) {
	appID := flagAppID
	if appID == "" {
		appID = os.Getenv("FB_APP_ID")
	}
	appSecret := flagAppSecret
	if appSecret == "" {
		appSecret = os.Getenv("FB_APP_SECRET")
	}
	if appID == "" || appSecret == "" {
		return "", "", fmt.Errorf("FB_APP_ID and FB_APP_SECRET required (set via --app-id/--app-secret flags or environment variables)")
	}
	return appID, appSecret, nil
}
