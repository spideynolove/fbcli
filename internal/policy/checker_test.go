package policy

import "testing"

func TestReadonlyBlocksMutating(t *testing.T) {
	t.Fatal("TODO: implement TestReadonlyBlocksMutating - verify Checker blocks commands with IsMutating=true annotation when cfg.Readonly=true")
}

func TestReadonlyAllowsReadOnly(t *testing.T) {
	t.Fatal("TODO: implement TestReadonlyAllowsReadOnly - verify Checker allows commands without IsMutating annotation when cfg.Readonly=true")
}

func TestAllowlistBlocksDenied(t *testing.T) {
	t.Fatal("TODO: implement TestAllowlistBlocksDenied - verify Checker blocks commands not in Allowlist when Allowlist is non-empty")
}

func TestAllowlistAllowsListed(t *testing.T) {
	t.Fatal("TODO: implement TestAllowlistAllowsListed - verify Checker allows commands in Allowlist when Allowlist is non-empty")
}

func TestEmptyAllowlistAllowsAll(t *testing.T) {
	t.Fatal("TODO: implement TestEmptyAllowlistAllowsAll - verify Checker allows all commands when Allowlist is empty")
}

func TestAllowlistGlobPatterns(t *testing.T) {
	t.Fatal("TODO: implement TestAllowlistGlobPatterns - verify Allowlist supports glob patterns like 'posts:*' matching 'posts create'")
}

func TestCheckCommand(t *testing.T) {
	t.Fatal("TODO: implement TestCheckCommand - verify CheckCommand combines readonly and allowlist checks")
}
