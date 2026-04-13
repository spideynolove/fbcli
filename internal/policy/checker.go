package policy

import (
	"fmt"
	"path/filepath"
	"strings"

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
	name := cmd.Name()
	if name == "__complete" || name == "__completeNoDesc" || name == "__completeCompDirective" || name == "completion" {
		return nil
	}

	cmdPath := cmd.CommandPath()
	cmdPath = strings.TrimPrefix(cmdPath, "fb ")
	if cmdPath == "fb" {
		cmdPath = ""
	}

	if c.cfg.Readonly {
		if c.isMutatingChain(cmd) {
			return fmt.Errorf("command %q blocked: readonly mode is enabled", cmdPath)
		}
	}

	if len(c.cfg.Allowlist) > 0 {
		matched := false
		for _, pattern := range c.cfg.Allowlist {
			if matchGlob(pattern, cmdPath) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("command %q not allowed by policy", cmdPath)
		}
	}

	return nil
}

func (c *Checker) isMutatingChain(cmd *cobra.Command) bool {
	for cur := cmd; cur != nil; cur = cur.Parent() {
		if cur.Annotations[IsMutating] == "true" {
			return true
		}
	}
	return false
}

func (c *Checker) IsAllowed(cmdPath string) bool {
	if len(c.cfg.Allowlist) == 0 {
		return true
	}
	for _, pattern := range c.cfg.Allowlist {
		if matchGlob(pattern, cmdPath) {
			return true
		}
	}
	return false
}

func (c *Checker) IsMutating(cmd *cobra.Command) bool {
	return c.isMutatingChain(cmd)
}

func matchGlob(pattern, s string) bool {
	normalized := strings.ReplaceAll(pattern, ":", " ")
	matched, _ := filepath.Match(normalized, s)
	return matched
}
