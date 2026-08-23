package negotiation

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug05_MissingCapabilityDegrades(t *testing.T) {
	r := Negotiate([]string{"compress"}, nil, nil)
	if got := r.Verdict(); got != model.ProofDegrade {
		t.Fatalf("单端能力缺失应为 degrade，得到 %s", got)
	}
}
