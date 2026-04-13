package schema

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/invopop/jsonschema"
	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spf13/cobra"
)

func NewSchemaExportCmd(rootCmd *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:       "export [post|all]",
		Short:     "Export JSON schemas for CLI data types",
		Args:      cobra.ExactValidArgs(1),
		ValidArgs: []string{"post", "all"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExport(cmd.OutOrStdout(), args[0])
		},
	}
	return cmd
}

func runExport(w io.Writer, typeName string) error {
	switch typeName {
	case "post":
		s := jsonschema.Reflect(&meta.Post{})
		data, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling post schema: %w", err)
		}
		_, err = w.Write(data)
		return err
	case "all":
		postSchema := jsonschema.Reflect(&meta.Post{})
		combined := map[string]interface{}{
			"$schema":      "https://json-schema.org/draft/2020-12/schema",
			"title":        "fbcli Schemas",
			"definitions":  map[string]interface{}{"Post": postSchema},
		}
		data, err := json.MarshalIndent(combined, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling combined schema: %w", err)
		}
		_, err = w.Write(data)
		return err
	default:
		return fmt.Errorf("unknown type %q: valid types are post, all", typeName)
	}
}
