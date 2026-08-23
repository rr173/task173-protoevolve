package store

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug07_StaleFieldUpdateConflicts(t *testing.T) {
	s, err := Open(t.TempDir() + "/state.db")
	if err != nil { t.Fatal(err) }
	defer s.Close()
	pr, mr := NewProtocolRepo(s.DB()), NewMessageRepo(s.DB())
	p := &model.Protocol{Name: "wire", Owner: "qa"}; if err := pr.CreateProtocol(p); err != nil { t.Fatal(err) }
	v := &model.ProtocolVersion{ProtocolID: p.ID, Major: 1}; if err := pr.CreateVersion(v); err != nil { t.Fatal(err) }
	m := &model.Message{VersionID: v.ID, Name: "hello"}; if err := mr.CreateMessage(m); err != nil { t.Fatal(err) }
	f := &model.Field{MessageID: m.ID, Number: 1, Name: "x", Type: "string", Semantics: model.FieldOptional}; if err := mr.AddField(f); err != nil { t.Fatal(err) }
	a, _ := mr.GetField(f.ID); b, _ := mr.GetField(f.ID)
	a.Semantics = model.FieldRequired; if err := mr.UpdateFieldSemantics(a); err != nil { t.Fatal(err) }
	b.Semantics = model.FieldDeprecated
	if err := mr.UpdateFieldSemantics(b); err == nil { t.Fatal("陈旧变更计数必须触发冲突") }
}
