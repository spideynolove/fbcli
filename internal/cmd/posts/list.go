package posts

import (
	"context"
	"fmt"
	"io"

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
	Short:   "List recent Page posts",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		outputFmt := outputFromCmd(cmd)
		verbose, _ := cmd.Flags().GetBool("verbose")

		pageID, err := resolvePageID(cmd, cfg)
		if err != nil {
			return err
		}

		token, err := resolvePageToken(cmd, account, pageID)
		if err != nil {
			return err
		}

		return runListCommand(cmd.Context(), token, pageID, listLimit, listAfter, outputFmt, verbose, cmd.OutOrStdout(), cmd.ErrOrStderr(), "")
	},
}

func init() {
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Maximum number of posts to return (0 = API default)")
	listCmd.Flags().StringVar(&listAfter, "after", "", "Pagination cursor for next page of results")
}

func runListCommand(ctx context.Context, token string, pageID string, limit int, after string, outputFmt string, verbose bool, out io.Writer, errOut io.Writer, baseURL string) error {
	opts := []meta.ClientOption{meta.WithVerbose(verbose)}
	if baseURL != "" {
		opts = append(opts, meta.WithBaseURL(baseURL))
	}
	client := meta.NewClient(token, opts...)

	posts, result, err := client.GetPosts(ctx, pageID, limit, after)
	if err != nil {
		return fmt.Errorf("failed to list posts: %w", err)
	}

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", posts, nil, nil)
		if rErr != nil {
			return rErr
		}
		if renderErr := renderer.Render(out); renderErr != nil {
			return renderErr
		}
	} else {
		headers := []string{"ID", "Message", "Created", "Status"}
		rows := make([][]string, len(posts))
		for i, p := range posts {
			msg := p.Message
			if len(msg) > 50 {
				msg = msg[:50] + "..."
			}
			status := "published"
			if !p.IsPublished {
				status = "scheduled"
			}
			rows[i] = []string{p.ID, msg, p.CreatedTime, status}
		}

		renderer, rErr := output.NewRenderer(outputFmt, posts, headers, rows)
		if rErr != nil {
			return rErr
		}
		if renderErr := renderer.Render(out); renderErr != nil {
			return renderErr
		}
	}

	if result != nil && result.Paging != nil && result.Paging.Cursors.After != "" {
		fmt.Fprintf(errOut, "More results: use --after %s\n", result.Paging.Cursors.After)
	}

	return nil
}
