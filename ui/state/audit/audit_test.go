package audit_test

import (
	"testing"

	. "nextopsx/ui/state"
)

func TestAuditWithoutBackend(t *testing.T) {
	a := &State{}
	a.LoadAudit()
	if a.Audit.Loading || a.Audit.Err != "后端未初始化" {
		t.Fatalf("audit state = %+v", a.Audit)
	}
}
