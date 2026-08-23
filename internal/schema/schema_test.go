package schema

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestParseSemantics(t *testing.T) {
	cases := map[string]string{
		"added":      model.FieldAdded,
		"optional":   model.FieldOptional,
		"required":   model.FieldRequired,
		"deprecated": model.FieldDeprecated,
		"reserved":   model.FieldReserved,
	}
	for in, want := range cases {
		got, err := ParseSemantics(in)
		if err != nil || got != want {
			t.Errorf("ParseSemantics(%s)=%s,%v 期望 %s", in, got, err, want)
		}
	}
	if _, err := ParseSemantics("bogus"); err == nil {
		t.Error("非法语义应报错")
	}
}

func TestCanTransition(t *testing.T) {
	ok := map[[2]string]bool{
		{model.FieldAdded, model.FieldOptional}:       true,
		{model.FieldAdded, model.FieldRequired}:       true,
		{model.FieldOptional, model.FieldRequired}:    true,
		{model.FieldOptional, model.FieldDeprecated}:  true,
		{model.FieldRequired, model.FieldDeprecated}:  true,
		{model.FieldDeprecated, model.FieldReserved}:  true,
		{model.FieldRequired, model.FieldOptional}:    false, // 收紧后不可放松
		{model.FieldReserved, model.FieldOptional}:    false, // 保留字段不可恢复
		{model.FieldDeprecated, model.FieldRequired}:  false,
	}
	for pair, want := range ok {
		if got := CanTransition(pair[0], pair[1]); got != want {
			t.Errorf("CanTransition(%s,%s)=%v 期望 %v", pair[0], pair[1], got, want)
		}
	}
}

func TestValidateVersionDuplicateFieldNumber(t *testing.T) {
	msg := model.Message{ID: 1, Name: "m"}
	fields := []model.Field{
		{MessageID: 1, Number: 1, Name: "a", Type: "string", Semantics: model.FieldOptional},
		{MessageID: 1, Number: 1, Name: "b", Type: "string", Semantics: model.FieldOptional},
	}
	problems := ValidateVersion([]model.Message{msg}, map[int64][]model.Field{1: fields})
	if len(problems) == 0 {
		t.Fatal("重复字段号应产生校验问题")
	}
}

func TestValidateVersionRequiredWithDefault(t *testing.T) {
	msg := model.Message{ID: 1, Name: "m"}
	fields := []model.Field{
		{MessageID: 1, Number: 1, Name: "a", Type: "string", Semantics: model.FieldRequired, HasDefault: true},
	}
	problems := ValidateVersion([]model.Message{msg}, map[int64][]model.Field{1: fields})
	if len(problems) == 0 {
		t.Fatal("必需字段携带默认值应产生校验问题")
	}
}

func TestValidateVersionIllegalType(t *testing.T) {
	msg := model.Message{ID: 1, Name: "m"}
	fields := []model.Field{
		{MessageID: 1, Number: 1, Name: "a", Type: "object", Semantics: model.FieldOptional},
	}
	problems := ValidateVersion([]model.Message{msg}, map[int64][]model.Field{1: fields})
	if len(problems) == 0 {
		t.Fatal("非法类型应产生校验问题")
	}
}

func TestIsAllowedType(t *testing.T) {
	if !IsAllowedType("int32") || !IsAllowedType("message") || !IsAllowedType("bytes") {
		t.Error("合法类型未通过")
	}
	if IsAllowedType("anything") {
		t.Error("非法类型未拦截")
	}
}
