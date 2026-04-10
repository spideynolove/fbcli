package cli

import (
	"context"

	"github.com/spideynolove/fbcli/internal/config"
)

func ConfigFromContext(ctx context.Context) *config.Config {
	return config.FromContext(ctx)
}
