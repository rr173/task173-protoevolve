package store

import (
	"testing"

	"task173-protoevolve/internal/model"
)

// newTestStore 打开一个内存数据库并返回已迁移的 Store。
func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// publish 简单地把版本直接置为已发布，跳过校验流程以聚焦区间解析测试。
func publish(t *testing.T, r *ProtocolRepo, versionID int64) {
	t.Helper()
	v, err := r.GetVersion(versionID)
	if err != nil {
		t.Fatalf("GetVersion 失败: %v", err)
	}
	v.Status = model.VersionPublished
	if err := r.UpdateVersionStatus(v); err != nil {
		t.Fatalf("UpdateVersionStatus 失败: %v", err)
	}
}

// retire 简单地把版本直接置为已废止。
func retire(t *testing.T, r *ProtocolRepo, versionID int64) {
	t.Helper()
	v, err := r.GetVersion(versionID)
	if err != nil {
		t.Fatalf("GetVersion 失败: %v", err)
	}
	v.Status = model.VersionRetired
	if err := r.UpdateVersionStatus(v); err != nil {
		t.Fatalf("UpdateVersionStatus 失败: %v", err)
	}
}

func TestResolveVersionPicksHighestInRange(t *testing.T) {
	s := newTestStore(t)
	r := s.db
	protoRepo := NewProtocolRepo(r)
	_ = protoRepo // 使用以避免未引用告警
	repo := NewProtocolRepo(r)

	var pid int64 = 1
	// 创建协议占位，避免外键约束失败。
	if _, err := r.Exec(`INSERT INTO protocols(id,name,owner,created_at) VALUES(1,'p','o','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("插入协议失败: %v", err)
	}

	v100 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 0, Patch: 0}
	v110 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 1, Patch: 0}
	v120 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 2, Patch: 0}
	for _, v := range []*model.ProtocolVersion{v100, v110, v120} {
		if err := repo.CreateVersion(v); err != nil {
			t.Fatalf("CreateVersion 失败: %v", err)
		}
		publish(t, repo, v.ID)
	}

	// 区间 [1.0, 1.2] 内最高可用版本应为 1.2。
	got, err := repo.ResolveVersion(pid, 1, 0, 1, 2)
	if err != nil {
		t.Fatalf("ResolveVersion 失败: %v", err)
	}
	if got.Major != 1 || got.Minor != 2 {
		t.Fatalf("期望 1.2，实际 %s", got.VersionKey())
	}
}

func TestResolveVersionSkipsRetired(t *testing.T) {
	s := newTestStore(t)
	r := s.db
	repo := NewProtocolRepo(r)

	if _, err := r.Exec(`INSERT INTO protocols(id,name,owner,created_at) VALUES(1,'p','o','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("插入协议失败: %v", err)
	}

	var pid int64 = 1
	v100 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 0, Patch: 0}
	v110 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 1, Patch: 0}
	v120 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 2, Patch: 0}
	for _, v := range []*model.ProtocolVersion{v100, v110, v120} {
		if err := repo.CreateVersion(v); err != nil {
			t.Fatalf("CreateVersion 失败: %v", err)
		}
		publish(t, repo, v.ID)
	}

	// 废止最高版本 1.2：区间解析应回退到 1.1，而非仍选中已废止的 1.2。
	retire(t, repo, v120.ID)

	got, err := repo.ResolveVersion(pid, 1, 0, 1, 2)
	if err != nil {
		t.Fatalf("ResolveVersion 失败: %v", err)
	}
	if got.Status == model.VersionRetired {
		t.Fatalf("不应返回已废止版本，实际状态 %s (version=%s)", got.Status, got.VersionKey())
	}
	if got.Major != 1 || got.Minor != 1 {
		t.Fatalf("跳过已废止 1.2 后应解析为 1.1，实际 %s", got.VersionKey())
	}
}

func TestResolveVersionAllRetired(t *testing.T) {
	s := newTestStore(t)
	r := s.db
	repo := NewProtocolRepo(r)

	if _, err := r.Exec(`INSERT INTO protocols(id,name,owner,created_at) VALUES(1,'p','o','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("插入协议失败: %v", err)
	}

	var pid int64 = 1
	v100 := &model.ProtocolVersion{ProtocolID: pid, Major: 1, Minor: 0, Patch: 0}
	if err := repo.CreateVersion(v100); err != nil {
		t.Fatalf("CreateVersion 失败: %v", err)
	}
	publish(t, repo, v100.ID)
	retire(t, repo, v100.ID)

	// 区间内仅有已废止版本，应解析失败。
	_, err := repo.ResolveVersion(pid, 1, 0, 1, 0)
	if err == nil {
		t.Fatalf("区间内仅已废止版本应返回错误，实际成功")
	}
	if !model.IsNotFound(err) {
		t.Fatalf("应返回 ErrNotFound，实际 %v", err)
	}
}

func TestResolveVersionEmptyRange(t *testing.T) {
	s := newTestStore(t)
	r := s.db
	repo := NewProtocolRepo(r)

	if _, err := r.Exec(`INSERT INTO protocols(id,name,owner,created_at) VALUES(1,'p','o','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("插入协议失败: %v", err)
	}

	var pid int64 = 1
	// 区间内无任何版本。
	if _, err := repo.ResolveVersion(pid, 2, 0, 2, 9); err == nil {
		t.Fatalf("空区间应返回错误，实际成功")
	}
}
