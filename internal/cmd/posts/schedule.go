package posts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spideynolove/fbcli/internal/output"
	"github.com/spideynolove/fbcli/internal/policy"
	"github.com/spf13/cobra"
)

var (
	scheduleMessage   string
	schedulePublishAt string
	scheduleIn        string
)

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Schedule a post for future publication",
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

		return runScheduleCommand(cmd.Context(), token, pageID, scheduleMessage, schedulePublishAt, scheduleIn, outputFmt, verbose, dryRun, cmd.OutOrStdout(), cmd.ErrOrStderr(), "")
	},
}

func init() {
	scheduleCmd.Flags().StringVar(&scheduleMessage, "message", "", "Post message text (required)")
	scheduleCmd.Flags().StringVar(&schedulePublishAt, "publish-at", "", "Absolute publish time (RFC 3339, e.g. 2025-12-31T23:59:59Z)")
	scheduleCmd.Flags().StringVar(&scheduleIn, "in", "", "Relative publish time (Go duration, e.g. 2h, 30m, 1h30m)")
	scheduleCmd.MarkFlagRequired("message")
}

func runScheduleCommand(ctx context.Context, token string, pageID string, message string, publishAt string, in string, outputFmt string, verbose bool, dryRun bool, out io.Writer, errOut io.Writer, baseURL string) error {
	if publishAt == "" && in == "" {
		return fmt.Errorf("specify exactly one of --publish-at or --in")
	}
	if publishAt != "" && in != "" {
		return fmt.Errorf("specify exactly one of --publish-at or --in, not both")
	}

	var publishTime int64
	if publishAt != "" {
		t, err := time.Parse(time.RFC3339, publishAt)
		if err != nil {
			return fmt.Errorf("invalid --publish-at format: %w (expected RFC 3339 like 2025-12-31T23:59:59Z)", err)
		}
		publishTime = t.Unix()
	} else {
		d, err := time.ParseDuration(in)
		if err != nil {
			return fmt.Errorf("invalid --in duration: %w (examples: 2h, 30m, 1h30m)", err)
		}
		publishTime = time.Now().Add(d).Unix()
	}

	if dryRun {
		payload := map[string]interface{}{
			"message":                message,
			"published":              false,
			"scheduled_publish_time": publishTime,
		}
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

	post, err := client.SchedulePost(ctx, pageID, message, publishTime)
	if err != nil {
		return fmt.Errorf("failed to schedule post: %w", err)
	}

	if outputFmt == "json" {
		renderer, rErr := output.NewRenderer("json", post, nil, nil)
		if rErr != nil {
			return rErr
		}
		return renderer.Render(out)
	}

	headers := []string{"ID", "Message", "Scheduled"}
	rows := [][]string{{post.ID, post.Message, fmt.Sprintf("%d", publishTime)}}

	renderer, rErr := output.NewRenderer(outputFmt, post, headers, rows)
	if rErr != nil {
		return rErr
	}
	if renderErr := renderer.Render(out); renderErr != nil {
		return renderErr
	}

	fmt.Fprintf(errOut, "Post scheduled: %s\n", post.ID)
	return nil
}
