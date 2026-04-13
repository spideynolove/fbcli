package posts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/policy"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <post-id>",
	Short: "Delete a post",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{
		policy.IsMutating:    "true",
		policy.ConfirmPrompt: "This will permanently delete the post",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		verbose, _ := cmd.Flags().GetBool("verbose")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		postID := args[0]

		pageID, err := resolvePageID(cmd, cfg)
		if err != nil {
			return err
		}

		token, err := resolvePageToken(cmd, account, pageID)
		if err != nil {
			return err
		}

		return runDeleteCommand(cmd.Context(), token, postID, verbose, dryRun, cmd.OutOrStdout(), cmd.ErrOrStderr(), cmd, "")
	},
}

func runDeleteCommand(ctx context.Context, token string, postID string, verbose bool, dryRun bool, out io.Writer, errOut io.Writer, cmd *cobra.Command, baseURL string) error {
	if cmd != nil {
		if err := confirmAction(cmd, fmt.Sprintf("delete post %s", postID)); err != nil {
			return err
		}
	}

	if dryRun {
		payload := map[string]string{"id": postID, "action": "delete"}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling dry-run payload: %w", err)
		}
		fmt.Fprintln(out, string(data))
		return nil
	}

	opts := []meta.ClientOption{meta.WithVerbose(verbose)}
	if baseURL != "" {
		opts = append(opts, meta.WithBaseURL(baseURL))
	}
	client := meta.NewClient(token, opts...)

	if err := client.DeletePost(ctx, postID); err != nil {
		return fmt.Errorf("failed to delete post %s: %w", postID, err)
	}

	fmt.Fprintf(errOut, "Post deleted: %s\n", postID)
	return nil
}
