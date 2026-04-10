package pages

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/output"
	"github.com/spf13/cobra"
)

var (
	listLimit int
	listAfter string
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all Facebook Pages you can administer",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		outputFmt := outputFromCmd(cmd)
		verbose, _ := cmd.Flags().GetBool("verbose")

		store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
		if err != nil {
			return fmt.Errorf("creating keyring store: %w", err)
		}

		token, err := store.GetUserToken(account)
		if err != nil {
			return fmt.Errorf("not authenticated: %w", err)
		}

		return runPagesListCommand(cmd.Context(), token, listLimit, listAfter, outputFmt, verbose, cmd.OutOrStdout(), cmd.ErrOrStderr(), "")
	},
}

func init() {
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Maximum number of pages to return (0 = API default of 25)")
	listCmd.Flags().StringVar(&listAfter, "after", "", "Pagination cursor for next page of results")
}

func runPagesListCommand(ctx context.Context, token string, limit int, after string, outputFmt string, verbose bool, out io.Writer, errOut io.Writer, baseURL string) error {
	opts := []meta.ClientOption{meta.WithVerbose(verbose)}
	if baseURL != "" {
		opts = append(opts, meta.WithBaseURL(baseURL))
	}
	client := meta.NewClient(token, opts...)

	pages, result, err := client.GetPages(ctx, limit, after)
	if err != nil {
		return fmt.Errorf("failed to list pages: %w", err)
	}

	sanitized := make([]auth.Page, len(pages))
	for i, p := range pages {
		sanitized[i] = p
		sanitized[i].AccessToken = ""
	}

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", sanitized, nil, nil)
		if rErr != nil {
			return rErr
		}
		return renderer.Render(out)
	}

	headers := []string{"ID", "Name", "Category", "Tasks"}
	rows := make([][]string, len(sanitized))
	for i, p := range sanitized {
		rows[i] = []string{p.ID, p.Name, p.Category, strings.Join(p.Tasks, ", ")}
	}

	renderer, rErr := output.NewRenderer(outputFmt, sanitized, headers, rows)
	if rErr != nil {
		return rErr
	}
	if renderErr := renderer.Render(out); renderErr != nil {
		return renderErr
	}

	if result != nil && result.Paging != nil && result.Paging.Cursors.After != "" {
		fmt.Fprintf(errOut, "More results: use --after %s\n", result.Paging.Cursors.After)
	}

	return nil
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
