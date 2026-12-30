package policy_test

import (
	"testing"

	. "nextopsx/ui/state"
	"nextopsx/ui/state/policy"
)

func TestApprovalPolicyWithoutBackend(t *testing.T) {
	a := &State{}
	a.LoadApprovalPolicy()
	if a.Policy.Loading || a.Policy.Err != "后端未初始化" {
		t.Fatalf("policy state = %+v", a.Policy)
	}
	a.Policy.Err = ""
	a.SaveApprovalPolicy()
	if a.Policy.Err != "后端未初始化" {
		t.Fatalf("save err = %q", a.Policy.Err)
	}
}

func TestParseWhitelistKeepsSpaces(t *testing.T) {
	got := policy.ParseWhitelist("df -h\nfree -m,uptime\n\ndf -h\r\n")
	want := []string{"df -h", "free -m", "uptime"}
	if len(got) != len(want) {
		t.Fatalf("whitelist = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("whitelist = %q, want %q", got, want)
		}
	}
}
