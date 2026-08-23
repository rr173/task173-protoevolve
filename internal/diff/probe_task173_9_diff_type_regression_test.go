package diff

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug09_DiffLabelsTypeChanges(t *testing.T) {
	a := []model.Message{{ID: 1, Name: "hello"}}
	b := []model.Message{{ID: 2, Name: "hello"}}
	fa := map[int64][]model.Field{1: {{Number: 1, Name: "id", Type: "int32", Semantics: model.FieldOptional}}}
	fb := map[int64][]model.Field{2: {{Number: 1, Name: "id", Type: "int64", Semantics: model.FieldOptional}}}
	entries := Compute(a, fa, b, fb)
	if len(entries) != 1 || entries[0].Change != "type" {
		t.Fatalf("类型变化应标记为 type，得到 %#v", entries)
	}
}
