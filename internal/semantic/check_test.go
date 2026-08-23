package semantic

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func mkField(num int, name, ftype, sem string, hasDefault bool) *model.Field {
	return &model.Field{Number: num, Name: name, Type: ftype, Semantics: sem, HasDefault: hasDefault}
}

func TestRequiredFieldMissingReceiver(t *testing.T) {
	sender := map[int]*model.Field{1: mkField(1, "greeting", "string", model.FieldRequired, false)}
	receiver := map[int]*model.Field{}
	checks := CheckFieldReadWrite("c2s", "hello", sender, receiver, false)
	if len(checks) != 1 {
		t.Fatalf("期望 1 条检查，实际 %d", len(checks))
	}
	if checks[0].Verdict != model.ProofIncompatible {
		t.Fatalf("期望 incompatible，实际 %s", checks[0].Verdict)
	}
}

func TestRequiredFieldWithDefaultDegrades(t *testing.T) {
	sender := map[int]*model.Field{1: mkField(1, "nonce", "int64", model.FieldRequired, true)}
	receiver := map[int]*model.Field{}
	checks := CheckFieldReadWrite("c2s", "hello", sender, receiver, false)
	if checks[0].Verdict != model.ProofDegrade {
		t.Fatalf("期望 degrade，实际 %s", checks[0].Verdict)
	}
}

func TestOptionalUnknownIgnored(t *testing.T) {
	sender := map[int]*model.Field{1: mkField(1, "extra", "string", model.FieldOptional, false)}
	receiver := map[int]*model.Field{}
	checks := CheckFieldReadWrite("c2s", "hello", sender, receiver, false)
	if checks[0].Verdict != model.ProofCompatible {
		t.Fatalf("期望 compatible，实际 %s", checks[0].Verdict)
	}
}

func TestRejectUnknownTurnsOptionalToDegrade(t *testing.T) {
	sender := map[int]*model.Field{1: mkField(1, "extra", "string", model.FieldOptional, false)}
	receiver := map[int]*model.Field{}
	checks := CheckFieldReadWrite("c2s", "hello", sender, receiver, true)
	if checks[0].Verdict != model.ProofDegrade {
		t.Fatalf("期望 degrade，实际 %s", checks[0].Verdict)
	}
}

func TestTypeMismatchIncompatible(t *testing.T) {
	sender := map[int]*model.Field{1: mkField(1, "v", "string", model.FieldOptional, false)}
	receiver := map[int]*model.Field{1: mkField(1, "v", "int64", model.FieldOptional, false)}
	checks := CheckFieldReadWrite("c2s", "m", sender, receiver, false)
	if checks[0].Verdict != model.ProofIncompatible {
		t.Fatalf("期望 incompatible（类型不符），实际 %s", checks[0].Verdict)
	}
}

func TestReservedReceiverFieldBlocksWrite(t *testing.T) {
	sender := map[int]*model.Field{5: mkField(5, "v", "string", model.FieldOptional, false)}
	receiver := map[int]*model.Field{5: mkField(5, "v", "string", model.FieldReserved, false)}
	checks := CheckFieldReadWrite("c2s", "m", sender, receiver, false)
	if checks[0].Verdict != model.ProofIncompatible {
		t.Fatalf("期望 incompatible（保留字段禁止写入），实际 %s", checks[0].Verdict)
	}
}

func TestServerRequiredFieldMissingFromClient(t *testing.T) {
	sender := map[int]*model.Field{}
	receiver := map[int]*model.Field{1: mkField(1, "token", "string", model.FieldRequired, false)}
	checks := CheckFieldReadWrite("c2s", "auth", sender, receiver, false)
	if checks[0].Verdict != model.ProofIncompatible {
		t.Fatalf("期望 incompatible（服务端必需字段缺失），实际 %s", checks[0].Verdict)
	}
}

func TestWorstVerdictRanking(t *testing.T) {
	cases := []struct {
		a, b, want string
	}{
		{model.ProofCompatible, model.ProofCompatible, model.ProofCompatible},
		{model.ProofCompatible, model.ProofDegrade, model.ProofDegrade},
		{model.ProofDegrade, model.ProofIncompatible, model.ProofIncompatible},
	}
	for _, c := range cases {
		if got := WorstVerdict(c.a, c.b); got != c.want {
			t.Errorf("WorstVerdict(%s,%s)=%s，期望 %s", c.a, c.b, got, c.want)
		}
	}
}

func TestExpandMessagePairBothDirections(t *testing.T) {
	clientFields := []model.Field{*mkField(1, "greeting", "string", model.FieldRequired, false)}
	serverFields := []model.Field{*mkField(1, "greeting", "string", model.FieldRequired, false)}
	checks := ExpandMessagePair("hello", clientFields, serverFields, false, false)
	// c2s 与 s2c 各至少一条。
	counts := map[string]int{}
	for _, c := range checks {
		counts[c.Direction]++
	}
	if counts[model.DirectionClientToServer] == 0 || counts[model.DirectionServerToClient] == 0 {
		t.Fatalf("两个方向都应展开: %+v", counts)
	}
}
