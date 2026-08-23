package store

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug06_ResolveVersionSkipsRetired(t *testing.T) {
	s, err := Open(t.TempDir() + "/state.db")
	if err != nil { t.Fatal(err) }
	defer s.Close()
	r := NewProtocolRepo(s.DB())
	p := &model.Protocol{Name: "wire", Description: "", Owner: "qa"}
	if err := r.CreateProtocol(p); err != nil { t.Fatal(err) }
	v1 := &model.ProtocolVersion{ProtocolID: p.ID, Major: 1, Minor: 0, Patch: 0}
	v2 := &model.ProtocolVersion{ProtocolID: p.ID, Major: 1, Minor: 1, Patch: 0}
	if err := r.CreateVersion(v1); err != nil { t.Fatal(err) }
	if err := r.CreateVersion(v2); err != nil { t.Fatal(err) }
	v1.Status = model.VersionPublished
	if err := r.UpdateVersionStatus(v1); err != nil { t.Fatal(err) }
	v2.Status = model.VersionRetired
	if err := r.UpdateVersionStatus(v2); err != nil { t.Fatal(err) }
	got, err := r.ResolveVersion(p.ID, 1, 0, 1, 1)
	if err != nil || got.ID != v1.ID { t.Fatalf("应跳过 retired 版本，got=%#v err=%v", got, err) }
}
