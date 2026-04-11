package posts

import (
	"context"
	"fmt"
	"io"

	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/output"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <post-id>",
	Short: "Get details for a specific post",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		outputFmt := outputFromCmd(cmd)
		verbose, _ := cmd.Flags().GetBool("verbose")
		postID := args[0]

		pageID, err := resolvePageID(cmd, cfg)
		if err != nil {
			return err
		}

		token, err := resolvePageToken(cmd, account, pageID)
		if err != nil {
			return err
		}

		return runGetCommand(cmd.Context(), token, postID, outputFmt, verbose, cmd.OutOrStdout(), "")
	},
}

func runGetCommand(ctx context.Context, token string, postID string, outputFmt string, verbose bool, out io.Writer, baseURL string) error {
	opts := []meta.ClientOption{meta.WithVerbose(verbose)}
	if baseURL != "" {
		opts = append(opts, meta.WithBaseURL(baseURL))
	}
	client := meta.NewClient(token, opts...)

	post, err := client.GetPost(ctx, postID)
	if err != nil {
		return fmt.Errorf("failed to get post %s: %w", postID, err)
	}

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", post, nil, nil)
		if rErr != nil {
			return rErr
		}
		return renderer.Render(out)
	}

	headers := []string{"Field", "Value"}
	scheduledTime := ""
	if post.ScheduledPublishTime != nil {
		scheduledTime = fmt.Sprintf("%d", *post.ScheduledPublishTime)
	}
	reactions := "0"
	if post.Reactions != nil {
		reactions = fmt.Sprintf("%d", post.Reactions.Summary.TotalCount)
	}
	rows := [][]string{
		{"ID", post.ID},
		{"Message", post.Message},
		{"Created", post.CreatedTime},
		{"Updated", post.UpdatedTime},
		{"Permalink", post.PermalinkURL},
		{"Published", fmt.Sprintf("%t", post.IsPublished)},
		{"Scheduled Time", scheduledTime},
		{"Reactions", reactions},
		{"Comments", fmt.Sprintf("%d", post.CommentsCount)},
		{"Shares", fmt.Sprintf("%d", post.SharesCount)},
	}

	renderer, rErr := output.NewRenderer(outputFmt, post, headers, rows)
	if rErr != nil {
		return rErr
	}
	return renderer.Render(out)
}
