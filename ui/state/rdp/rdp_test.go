package rdp_test

import (
	"testing"

	hoststore "nextopsx/store/hosts"
	. "nextopsx/ui/state"
)

func TestOpenRDPWithoutBackend(t *testing.T) {
	a := &State{}
	a.Selected = &hoststore.TreeNode{NodeType: "host", Protocol: "winrm"}
	a.OpenRDP() // must not panic or touch state without a backend
	if a.ErrMsg != "" {
		t.Fatalf("err = %q", a.ErrMsg)
	}
}
