package semantic

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug03_ReservedReceiverRejectsWrites(t *testing.T) {
	sender := map[int]*model.Field{7: {Number: 7, Name: "legacy", Type: "string", Semantics: model.FieldOptional}}
	receiver := map[int]*model.Field{7: {Number: 7, Name: "legacy", Type: "string", Semantics: model.FieldReserved}}
	checks := CheckFieldReadWrite(model.DirectionClientToServer, "hello", sender, receiver, false)
	if len(checks) != 1 || checks[0].Verdict != model.ProofIncompatible {
		t.Fatalf("写入接收方保留字段必须不兼容，得到 %#v", checks)
	}
}
