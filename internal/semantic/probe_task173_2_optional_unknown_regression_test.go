package semantic

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug02_OptionalUnknownFieldDegrades(t *testing.T) {
	sender := map[int]*model.Field{1: {Number: 1, Name: "trace", Type: "string", Semantics: model.FieldOptional}}
	checks := CheckFieldReadWrite(model.DirectionClientToServer, "hello", sender, map[int]*model.Field{}, true)
	if len(checks) != 1 || checks[0].Verdict != model.ProofDegrade {
		t.Fatalf("接收方拒绝未知可选字段时应为 degrade，得到 %#v", checks)
	}
}
