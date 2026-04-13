package policy

import (
	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
)

type Checker struct {
	cfg *config.Config
}

func NewChecker(cfg *config.Config) *Checker {
	return &Checker{cfg: cfg}
}

func (c *Checker) CheckCommand(cmd *cobra.Command) error {
	return nil
}

func (c *Checker) IsAllowed(cmdPath string) bool {
	return true
}

func (c *Checker) IsMutating(cmd *cobra.Command) bool {
	_, ok := cmd.Annotations["IsMutating"]
	return ok
}

func matchGlob(pattern, s string) bool {
	return false
}
