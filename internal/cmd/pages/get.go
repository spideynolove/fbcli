package pages

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/output"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <page-id>",
	Short: "Get details for a specific Page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		outputFmt := outputFromCmd(cmd)
		verbose, _ := cmd.Flags().GetBool("verbose")
		pageID := args[0]

		store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
		if err != nil {
			return fmt.Errorf("creating keyring store: %w", err)
		}

		token, err := store.GetPageToken(account, pageID)
		if err != nil {
			token, err = store.GetUserToken(account)
			if err != nil {
				return fmt.Errorf("not authenticated: %w", err)
			}
		}

		client := meta.NewClient(token, meta.WithVerbose(verbose))
		return runPagesGetCommand(cmd.Context(), client, pageID, outputFmt, cmd.OutOrStdout())
	},
}

func runPagesGetCommand(ctx context.Context, client *meta.Client, pageID string, outputFmt string, out io.Writer) error {
	page, err := client.GetPageByID(ctx, pageID)
	if err != nil {
		return fmt.Errorf("failed to get page %s: %w", pageID, err)
	}

	sanitized := *page
	sanitized.AccessToken = ""

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", sanitized, nil, nil)
		if rErr != nil {
			return rErr
		}
		return renderer.Render(out)
	}

	headers := []string{"Field", "Value"}
	rows := [][]string{
		{"ID", sanitized.ID},
		{"Name", sanitized.Name},
		{"Category", sanitized.Category},
		{"Tasks", strings.Join(sanitized.Tasks, ", ")},
	}

	renderer, rErr := output.NewRenderer(outputFmt, sanitized, headers, rows)
	if rErr != nil {
		return rErr
	}
	return renderer.Render(out)
}
