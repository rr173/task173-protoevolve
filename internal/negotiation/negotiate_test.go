package negotiation

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestNegotiateAllShared(t *testing.T) {
	r := Negotiate([]string{"a", "b"}, []string{"b", "a"}, nil)
	if r.Verdict() != model.ProofCompatible {
		t.Fatalf("期望 compatible，实际 %s", r.Verdict())
	}
	if len(r.Negotiated) != 2 {
		t.Fatalf("协商成功应为 2 项: %v", r.Negotiated)
	}
	if len(r.Missing) != 0 || len(r.Conflict) != 0 {
		t.Fatalf("不应有缺失/冲突: %+v", r)
	}
}

func TestNegotiateMissingCapability(t *testing.T) {
	r := Negotiate([]string{"a"}, []string{"a", "b"}, nil)
	if r.Verdict() != model.ProofDegrade {
		t.Fatalf("期望 degrade，实际 %s", r.Verdict())
	}
	if len(r.Missing) != 1 || r.Missing[0] != "b" {
		t.Fatalf("缺失能力应为 b: %v", r.Missing)
	}
}

func TestNegotiateExclusiveConflict(t *testing.T) {
	rules := map[string][]string{"compression": {"zlib", "lz4"}}
	r := Negotiate([]string{"zlib"}, []string{"lz4"}, rules)
	if r.Verdict() != model.ProofIncompatible {
		t.Fatalf("期望 incompatible（互斥冲突），实际 %s", r.Verdict())
	}
	if len(r.Conflict) != 1 {
		t.Fatalf("应有 1 个互斥冲突: %v", r.Conflict)
	}
}

func TestNormalizeCapabilities(t *testing.T) {
	got := NormalizeCapabilities([]string{"b", "a", "b", "", " a "})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("归一化失败: %v", got)
	}
}

func TestCheckEndpointVersions(t *testing.T) {
	if err := CheckEndpointVersions(1, 0, 1, 2); err != nil {
		t.Fatalf("合法区间应通过: %v", err)
	}
	if err := CheckEndpointVersions(2, 0, 1, 9); !IsRangeError(err) {
		t.Fatalf("min>max 应报区间错误: %v", err)
	}
	if err := CheckEndpointVersions(1, 5, 1, 3); !IsRangeError(err) {
		t.Fatalf("同主版本下 min>max 应报区间错误: %v", err)
	}
}

func TestMergeVersionCapabilities(t *testing.T) {
	got := MergeVersionCapabilities([]string{"a"}, []string{"b", "a"})
	if len(got) != 2 {
		t.Fatalf("合并去重失败: %v", got)
	}
}

func TestDetectExclusiveRules(t *testing.T) {
	caps := []model.Capability{
		{Name: "zlib", ExclusiveKey: "compression"},
		{Name: "lz4", ExclusiveKey: "compression"},
		{Name: "keepalive", ExclusiveKey: ""},
	}
	rules := DetectExclusiveRules(caps)
	if len(rules) != 1 {
		t.Fatalf("应只有 1 个互斥组: %v", rules)
	}
	if len(rules["compression"]) != 2 {
		t.Fatalf("compression 组应有 2 个能力: %v", rules["compression"])
	}
}
