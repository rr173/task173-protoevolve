package negotiation

import "testing"

func TestBug04_ExclusiveCapabilitiesConflictAcrossSides(t *testing.T) {
	r := Negotiate([]string{"json"}, []string{"xml"}, map[string][]string{"wire": {"json", "xml"}})
	if len(r.Conflict) != 1 || r.Conflict[0] != "wire" {
		t.Fatalf("互斥能力跨两端同时启用必须冲突，得到 %#v", r)
	}
}
