package cli

import (
	"context"

	"github.com/spideynolove/fbcli/internal/config"
)

type ctxKey struct{}

type Context struct {
	Config *config.Config
}

func NewContext() *Context {
	return &Context{}
}

func ConfigFromContext(ctx context.Context) *config.Config {
	c, ok := ctx.Value(ctxKey{}).(*Context)
	if !ok || c == nil || c.Config == nil {
		return nil
	}
	return c.Config
}
