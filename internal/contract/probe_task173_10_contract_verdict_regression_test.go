package contract

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug10_ContractEntryKeepsWorstVerdict(t *testing.T) {
	steps := []model.ProofStep{
		{Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofDegrade},
		{Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofIncompatible},
	}
	entries := BuildEntries(steps)
	if len(entries) != 1 || entries[0].Verdict != model.ProofIncompatible {
		t.Fatalf("同一矩阵条目应保留最严重的不兼容结论，得到 %#v", entries)
	}
}
