package policy

import (
	"strings"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
)

func newTestCmd(use string, annotations map[string]string, parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{Use: use, Annotations: annotations}
	if parent != nil {
		parent.AddCommand(cmd)
	}
	return cmd
}

func TestReadonlyBlocksMutating(t *testing.T) {
	cfg := &config.Config{Readonly: true}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	mutating := newTestCmd("create", map[string]string{IsMutating: "true"}, postsGrp)

	err := checker.CheckCommand(mutating)
	if err == nil {
		t.Fatal("expected error for mutating command in readonly mode")
	}
	if !strings.Contains(err.Error(), "readonly mode") {
		t.Fatalf("expected error to contain 'readonly mode', got: %v", err)
	}
}

func TestReadonlyAllowsReadOnly(t *testing.T) {
	cfg := &config.Config{Readonly: true}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	readOnly := newTestCmd("list", nil, postsGrp)

	err := checker.CheckCommand(readOnly)
	if err != nil {
		t.Fatalf("expected nil error for read-only command in readonly mode, got: %v", err)
	}
}

func TestAllowlistBlocksDenied(t *testing.T) {
	cfg := &config.Config{Allowlist: []string{"pages list"}}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	cmd := newTestCmd("create", nil, postsGrp)

	err := checker.CheckCommand(cmd)
	if err == nil {
		t.Fatal("expected error for command not in allowlist")
	}
	if !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("expected error to contain 'not allowed', got: %v", err)
	}
}

func TestAllowlistAllowsListed(t *testing.T) {
	cfg := &config.Config{Allowlist: []string{"posts create"}}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	cmd := newTestCmd("create", nil, postsGrp)

	err := checker.CheckCommand(cmd)
	if err != nil {
		t.Fatalf("expected nil error for command in allowlist, got: %v", err)
	}
}

func TestEmptyAllowlistAllowsAll(t *testing.T) {
	cfg := &config.Config{Allowlist: []string{}}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	cmd := newTestCmd("create", map[string]string{IsMutating: "true"}, postsGrp)

	err := checker.CheckCommand(cmd)
	if err != nil {
		t.Fatalf("expected nil error with empty allowlist, got: %v", err)
	}
}

func TestAllowlistGlobPatterns(t *testing.T) {
	cfg := &config.Config{Allowlist: []string{"posts:*"}}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	cmd := newTestCmd("create", nil, postsGrp)

	err := checker.CheckCommand(cmd)
	if err != nil {
		t.Fatalf("expected nil error for glob match 'posts:*' against 'posts create', got: %v", err)
	}
}

func TestCheckCommand(t *testing.T) {
	cfg := &config.Config{
		Readonly:  true,
		Allowlist: []string{"posts create"},
	}
	checker := NewChecker(cfg)

	root := &cobra.Command{Use: "fb"}
	postsGrp := newTestCmd("posts", nil, root)
	mutating := newTestCmd("create", map[string]string{IsMutating: "true"}, postsGrp)

	err := checker.CheckCommand(mutating)
	if err == nil {
		t.Fatal("expected error: readonly should take precedence over allowlist")
	}
	if !strings.Contains(err.Error(), "readonly mode") {
		t.Fatalf("expected error to contain 'readonly mode', got: %v", err)
	}
}
