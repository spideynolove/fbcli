package posts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/output"
	"github.com/spideynolove/fbcli/internal/policy"
	"github.com/spf13/cobra"
)

var createMessage string

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a published post",
	Args:  cobra.NoArgs,
	Annotations: map[string]string{
		policy.IsMutating: "true",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := configFromCmd(cmd)
		account := resolveAccount(accountFromFlags(cmd), cfg.DefaultAccount)
		outputFmt := outputFromCmd(cmd)
		verbose, _ := cmd.Flags().GetBool("verbose")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		pageID, err := resolvePageID(cmd, cfg)
		if err != nil {
			return err
		}

		token, err := resolvePageToken(cmd, account, pageID)
		if err != nil {
			return err
		}

		return runCreateCommand(cmd.Context(), token, pageID, createMessage, outputFmt, verbose, dryRun, cmd.OutOrStdout(), cmd.ErrOrStderr(), "")
	},
}

func init() {
	createCmd.Flags().StringVar(&createMessage, "message", "", "Post message text (required)")
	createCmd.MarkFlagRequired("message")
}

func runCreateCommand(ctx context.Context, token string, pageID string, message string, outputFmt string, verbose bool, dryRun bool, out io.Writer, errOut io.Writer, baseURL string) error {
	if dryRun {
		payload := map[string]string{"message": message}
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

	post, err := client.CreatePost(ctx, pageID, message)
	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", post, nil, nil)
		if rErr != nil {
			return rErr
		}
		return renderer.Render(out)
	}

	headers := []string{"ID", "Message", "Created"}
	rows := [][]string{{post.ID, post.Message, post.CreatedTime}}

	renderer, rErr := output.NewRenderer(outputFmt, post, headers, rows)
	if rErr != nil {
		return rErr
	}
	if renderErr := renderer.Render(out); renderErr != nil {
		return renderErr
	}

	fmt.Fprintf(errOut, "Post created: %s\n", post.ID)
	return nil
}
