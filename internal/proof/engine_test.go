package proof

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestHashInputsStable(t *testing.T) {
	v1 := &model.ProtocolVersion{ID: 1, Major: 1, Minor: 0, Patch: 0}
	v2 := &model.ProtocolVersion{ID: 2, Major: 1, Minor: 1, Patch: 0}
	msgs := []model.Message{{ID: 1, Name: "hello"}}
	a := HashInputs(v1, v2, msgs, msgs, []string{"compress"}, []string{"compress"})
	b := HashInputs(v1, v2, msgs, msgs, []string{"compress"}, []string{"compress"})
	if a != b {
		t.Fatalf("相同输入应产生相同哈希: %s vs %s", a, b)
	}
}

func TestHashInputsSensitiveToVersion(t *testing.T) {
	v1 := &model.ProtocolVersion{ID: 1, Major: 1, Minor: 0, Patch: 0}
	v2 := &model.ProtocolVersion{ID: 2, Major: 1, Minor: 1, Patch: 0}
	msgs := []model.Message{{ID: 1, Name: "hello"}}
	a := HashInputs(v1, v2, msgs, msgs, nil, nil)
	v3 := &model.ProtocolVersion{ID: 3, Major: 2, Minor: 0, Patch: 0}
	b := HashInputs(v1, v3, msgs, msgs, nil, nil)
	if a == b {
		t.Fatal("版本不同应产生不同哈希")
	}
}

func TestExtractEntriesDedup(t *testing.T) {
	steps := []model.ProofStep{
		{Seq: 0, Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofCompatible},
		{Seq: 1, Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofCompatible},
		{Seq: 2, Direction: model.DirectionServerToClient, Message: "hello", Verdict: model.ProofDegrade},
	}
	entries := ExtractEntries(steps)
	if len(entries) != 2 {
		t.Fatalf("应去重为 2 条: %+v", entries)
	}
}

func TestHashContractMatrixDistinguishesVerdicts(t *testing.T) {
	// 两个矩阵方向+消息相同但结论不同，哈希必须不同。
	compatible := []model.ContractEntry{
		{Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofCompatible},
	}
	incompatible := []model.ContractEntry{
		{Direction: model.DirectionClientToServer, Message: "hello", Verdict: model.ProofIncompatible},
	}
	a := HashContractMatrix(compatible)
	b := HashContractMatrix(incompatible)
	if a == b {
		t.Fatalf("结论不同应产生不同哈希: %s vs %s", a, b)
	}
}

func TestRunIncompatibleWhenRequiredFieldMissing(t *testing.T) {
	in := &Input{
		ClientVersion: &model.ProtocolVersion{ID: 1, Major: 1, Minor: 0, Patch: 0},
		ServerVersion: &model.ProtocolVersion{ID: 2, Major: 1, Minor: 1, Patch: 0},
		ClientMessages: []model.Message{{ID: 1, Name: "hello"}},
		ServerMessages: []model.Message{{ID: 2, Name: "hello"}},
		FieldsByMessage: map[int64][]model.Field{
			1: {{Number: 1, Name: "greeting", Type: "string", Semantics: model.FieldRequired}},
			// 服务端新增必需字段 token，客户端没有。
			2: {
				{Number: 1, Name: "greeting", Type: "string", Semantics: model.FieldRequired},
				{Number: 3, Name: "token", Type: "string", Semantics: model.FieldRequired},
			},
		},
	}
	out := Run(in)
	if out.Verdict != model.ProofIncompatible {
		t.Fatalf("期望 incompatible，实际 %s", out.Verdict)
	}
	if len(out.Steps) < 5 {
		t.Fatalf("步骤不完整: %d", len(out.Steps))
	}
}

func TestRunCompatibleWhenIdentical(t *testing.T) {
	in := &Input{
		ClientVersion: &model.ProtocolVersion{ID: 1, Major: 1, Minor: 0, Patch: 0},
		ServerVersion: &model.ProtocolVersion{ID: 2, Major: 1, Minor: 1, Patch: 0},
		ClientMessages: []model.Message{{ID: 1, Name: "hello"}},
		ServerMessages: []model.Message{{ID: 2, Name: "hello"}},
		FieldsByMessage: map[int64][]model.Field{
			1: {{Number: 1, Name: "greeting", Type: "string", Semantics: model.FieldOptional}},
			2: {{Number: 1, Name: "greeting", Type: "string", Semantics: model.FieldOptional}},
		},
		ClientCaps: []string{"compress"},
		ServerCaps: []string{"compress"},
	}
	out := Run(in)
	if out.Verdict != model.ProofCompatible {
		t.Fatalf("期望 compatible，实际 %s", out.Verdict)
	}
}
