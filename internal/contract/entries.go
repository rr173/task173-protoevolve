package contract

import (
	"sort"

	"task173-protoevolve/internal/model"
)

// BuildEntries 由证明步骤构建矩阵条目（消息级，去重并稳定排序）。
func BuildEntries(steps []model.ProofStep) []model.ContractEntry {
	seen := make(map[string]model.ContractEntry)
	for _, s := range steps {
		if s.Message == "" || s.Direction == "" {
			continue
		}
		key := s.Direction + "|" + s.Message
		prev, ok := seen[key]
		if !ok {
			seen[key] = model.ContractEntry{
				Direction: s.Direction,
				Message:   s.Message,
				Verdict:   s.Verdict,
			}
			continue
		}
		// 同方向同消息出现多条时取最严重结论。
		if rank(s.Verdict) > rank(prev.Verdict) {
			prev.Verdict = s.Verdict
			seen[key] = prev
		}
	}
	out := make([]model.ContractEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Direction != out[j].Direction {
			return out[i].Direction < out[j].Direction
		}
		return out[i].Message < out[j].Message
	})
	return out
}

// RankVerdict 返回结论严重程度排序。
func RankVerdict(v string) int {
	return rank(v)
}

func rank(v string) int {
	switch v {
	case model.ProofIncompatible:
		return 3
	case model.ProofDegrade:
		return 2
	case model.ProofCompatible:
		return 1
	}
	return 0
}
