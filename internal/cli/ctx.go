package cli

import "github.com/spideynolove/fbcli/internal/config"

type Context struct {
	Config *config.Config
}

func NewContext() *Context {
	return &Context{}
}
