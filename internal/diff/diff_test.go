package diff

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestComputeMessageAddedRemoved(t *testing.T) {
	clientMsgs := []model.Message{{ID: 1, Name: "hello"}, {ID: 2, Name: "bye"}}
	serverMsgs := []model.Message{{ID: 1, Name: "hello"}, {ID: 3, Name: "ping"}}
	entries := Compute(clientMsgs, nil, serverMsgs, nil)
	var kinds []string
	for _, e := range entries {
		kinds = append(kinds, e.Change)
	}
	hasRemoved, hasAdded := false, false
	for _, k := range kinds {
		if k == "removed" {
			hasRemoved = true
		}
		if k == "added" {
			hasAdded = true
		}
	}
	if !hasRemoved || !hasAdded {
		t.Fatalf("应同时检测到消息新增与移除: %v", kinds)
	}
}

func TestComputeFieldSemanticsChange(t *testing.T) {
	clientMsgs := []model.Message{{ID: 1, Name: "hello"}}
	serverMsgs := []model.Message{{ID: 1, Name: "hello"}}
	clientFields := map[int64][]model.Field{
		1: {{Number: 1, Name: "a", Type: "string", Semantics: model.FieldOptional}},
	}
	serverFields := map[int64][]model.Field{
		1: {{Number: 1, Name: "a", Type: "string", Semantics: model.FieldRequired}},
	}
	entries := Compute(clientMsgs, clientFields, serverMsgs, serverFields)
	found := false
	for _, e := range entries {
		if e.Kind == "field" && e.Change == "semantics" {
			found = true
		}
	}
	if !found {
		t.Fatalf("应检测到字段语义变化: %+v", entries)
	}
}

func TestComputeFieldAddedOnServerSide(t *testing.T) {
	clientMsgs := []model.Message{{ID: 1, Name: "hello"}}
	serverMsgs := []model.Message{{ID: 1, Name: "hello"}}
	clientFields := map[int64][]model.Field{1: nil}
	serverFields := map[int64][]model.Field{
		1: {{Number: 9, Name: "token", Type: "string", Semantics: model.FieldRequired}},
	}
	entries := Compute(clientMsgs, clientFields, serverMsgs, serverFields)
	found := false
	for _, e := range entries {
		if e.Kind == "field" && e.Change == "added" {
			found = true
		}
	}
	if !found {
		t.Fatalf("应检测到服务端新增字段: %+v", entries)
	}
}
