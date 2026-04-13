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
			m, err := matchGlob(pattern, cmdPath)
			if err != nil {
				return fmt.Errorf("checking allowlist: %w", err)
			}
			if m {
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

func (c *Checker) IsAllowed(cmdPath string) (bool, error) {
	if len(c.cfg.Allowlist) == 0 {
		return true, nil
	}
	for _, pattern := range c.cfg.Allowlist {
		matched, err := matchGlob(pattern, cmdPath)
		if err != nil {
			return false, fmt.Errorf("checking allowlist: %w", err)
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

func (c *Checker) IsMutating(cmd *cobra.Command) bool {
	return c.isMutatingChain(cmd)
}

func matchGlob(pattern, s string) (bool, error) {
	normalized := strings.ReplaceAll(pattern, ":", " ")
	matched, err := filepath.Match(normalized, s)
	if err != nil {
		return false, fmt.Errorf("invalid allowlist pattern %q: %w", pattern, err)
	}
	return matched, nil
}
