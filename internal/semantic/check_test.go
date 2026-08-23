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

func TestInt32WidensToInt64(t *testing.T) {
	// 发送方 int32 -> 接收方 int64：数值拓宽，应判兼容。
	if !TypeCompatible("int32", "int64") {
		t.Fatal("int32 发送方写入 int64 接收方应为兼容拓宽")
	}
	sender := map[int]*model.Field{1: mkField(1, "v", "int32", model.FieldOptional, false)}
	receiver := map[int]*model.Field{1: mkField(1, "v", "int64", model.FieldOptional, false)}
	checks := CheckFieldReadWrite("c2s", "m", sender, receiver, false)
	if checks[0].Verdict != model.ProofCompatible {
		t.Fatalf("期望 int32->int64 兼容，实际 %s：%s", checks[0].Verdict, checks[0].Reason)
	}
}

func TestNumericWideningRules(t *testing.T) {
	// 数值拓宽规则总览：窄整型可无损写入更宽整型。
	widenOK := []struct{ from, to string }{
		{"int32", "int64"},
		{"uint32", "uint64"},
		{"uint32", "int64"},
		{"sint32", "int32"},
		{"sint32", "int64"},
		{"sint64", "int64"},
	}
	for _, c := range widenOK {
		if !TypeCompatible(c.from, c.to) {
			t.Errorf("拓宽 %s -> %s 应判兼容", c.from, c.to)
		}
	}
	// 逆向（窄化）应判不兼容，确保拓宽是单向的。
	narrowBad := []struct{ from, to string }{
		{"int64", "int32"},
		{"uint64", "uint32"},
		{"int64", "sint32"},
	}
	for _, c := range narrowBad {
		if TypeCompatible(c.from, c.to) {
			t.Errorf("窄化 %s -> %s 不应判兼容", c.from, c.to)
		}
	}
}

func TestSameTypeAndUnrelatedType(t *testing.T) {
	// 同类型字段不受拓宽规则影响，仍判兼容。
	if !TypeCompatible("int32", "int32") || !TypeCompatible("int64", "int64") {
		t.Fatal("同类型应判兼容")
	}
	// 不相关类型仍判不兼容，确保正常字段检查不受影响。
	if TypeCompatible("string", "int64") || TypeCompatible("bool", "string") {
		t.Fatal("不相关类型应判不兼容")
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
