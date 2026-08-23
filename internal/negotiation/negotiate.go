// Package negotiation 匹配两端点能力声明，判定协商结果。
package negotiation

import (
	"sort"

	"task173-protoevolve/internal/model"
)

// Result 是一次能力协商的结果。
type Result struct {
	Negotiated []string           `json:"negotiated"`
	Missing    []string           `json:"missing"`
	Conflict   []string           `json:"conflict"`
	Exclusive  map[string][]string `json:"exclusive_conflicts,omitempty"`
}

// Negotiate 比较客户端与服务端的能力声明。
// 双方都声明的能力 -> 协商成功；仅一方声明 -> 缺失；互斥键内多个能力同时启用 -> 冲突。
func Negotiate(clientCaps, serverCaps []string, exclusiveRules map[string][]string) *Result {
	clientSet := toSet(clientCaps)
	serverSet := toSet(serverCaps)
	res := &Result{Exclusive: make(map[string][]string)}
	for c := range clientSet {
		if serverSet[c] {
			res.Negotiated = append(res.Negotiated, c)
		} else {
			res.Missing = append(res.Missing, c)
		}
	}
	for s := range serverSet {
		if !clientSet[s] {
			res.Missing = append(res.Missing, s)
		}
	}
	sort.Strings(res.Negotiated)
	sort.Strings(res.Missing)
	// 互斥检查：同一互斥键下，两端合计启用超过一个能力即冲突。
	// 只要客户端或服务端任一启用了组内某个能力，即计入启用集合；
	// 启用集合中不同能力多于一个，说明两端在互斥组内选择了不一致或同时开启了互斥项。
	for key, group := range exclusiveRules {
		enabled := make([]string, 0)
		for _, name := range group {
			if clientSet[name] || serverSet[name] {
				enabled = append(enabled, name)
			}
		}
		if len(enabled) > 1 {
			res.Conflict = append(res.Conflict, key)
			res.Exclusive[key] = enabled
		}
	}
	sort.Strings(res.Conflict)
	return res
}

// Verdict 汇总协商结果到证明结论。
func (r *Result) Verdict() string {
	if len(r.Conflict) > 0 {
		return model.ProofIncompatible
	}
	if len(r.Missing) > 0 {
		return model.ProofDegrade
	}
	return model.ProofCompatible
}

// Summary 生成人类可读摘要。
func (r *Result) Summary() string {
	if len(r.Conflict) > 0 {
		return "互斥能力冲突，协商失败"
	}
	if len(r.Missing) > 0 {
		return "存在缺失能力，部分功能降级"
	}
	return "全部能力协商成功"
}

// DetectExclusiveRules 从能力列表构造互斥规则映射（exclusive_key -> 能力名组）。
func DetectExclusiveRules(caps []model.Capability) map[string][]string {
	rules := make(map[string][]string)
	for _, c := range caps {
		if c.ExclusiveKey == "" {
			continue
		}
		rules[c.ExclusiveKey] = append(rules[c.ExclusiveKey], c.Name)
	}
	for k := range rules {
		sort.Strings(rules[k])
	}
	return rules
}

// MergeVersionCapabilities 合并两个版本的能力名（去重排序）。
func MergeVersionCapabilities(a, b []string) []string {
	set := make(map[string]bool)
	for _, s := range a {
		set[s] = true
	}
	for _, s := range b {
		set[s] = true
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func toSet(items []string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, s := range items {
		out[s] = true
	}
	return out
}
