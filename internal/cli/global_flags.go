package cli

import (
	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
)

var (
	Account  string
	Page     string
	Output   string
	DryRun   bool
	Confirm  bool
	Readonly bool
	Verbose  bool
)

func RegisterGlobalFlags(cmd *cobra.Command) {
	pf := cmd.PersistentFlags()

	pf.StringVarP(&Account, "account", "", "", "Select account context (or set FB_ACCOUNT)")
	pf.StringVarP(&Page, "page", "", "", "Select page context (or set FB_PAGE)")
	pf.StringVarP(&Output, "output", "o", "table", "Output format: json|table|plain")
	pf.BoolVarP(&DryRun, "dry-run", "", false, "Show what would happen without executing")
	pf.BoolVarP(&Confirm, "confirm", "", false, "Skip confirmation prompt for destructive actions")
	pf.BoolVarP(&Readonly, "readonly", "", false, "Block all mutating operations")
	pf.BoolVarP(&Verbose, "verbose", "v", false, "Enable diagnostic output to stderr")
}

func ResolveFlags(cmd *cobra.Command, cfg *config.Config) {
	pf := cmd.PersistentFlags()

	if pf.Changed("account") {
		cfg.DefaultAccount = Account
	}
	if pf.Changed("page") {
		cfg.DefaultPage = Page
	}
	if pf.Changed("output") {
		cfg.OutputFormat = Output
	}
	if pf.Changed("readonly") {
		cfg.Readonly = Readonly
	}
}
