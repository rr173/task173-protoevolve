package proof

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"task173-protoevolve/internal/model"
)

// HashInputs 计算证明输入指纹（版本 + 消息 + 能力）。
func HashInputs(clientVersion, serverVersion *model.ProtocolVersion,
	clientMsgs, serverMsgs []model.Message,
	clientCaps, serverCaps []string) string {
	h := sha256.New()
	fmt.Fprintf(h, "cv=%s|sv=%s\n", clientVersion.VersionKey(), serverVersion.VersionKey())
	fmt.Fprintf(h, "cm=%s\n", strings.Join(sortedMsgNames(clientMsgs), ","))
	fmt.Fprintf(h, "sm=%s\n", strings.Join(sortedMsgNames(serverMsgs), ","))
	fmt.Fprintf(h, "cc=%s\n", strings.Join(sortedCaps(clientCaps), ","))
	fmt.Fprintf(h, "sc=%s\n", strings.Join(sortedCaps(serverCaps), ","))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// HashContractMatrix 计算契约矩阵指纹：每个方向+消息+结论。
func HashContractMatrix(entries []model.ContractEntry) string {
	h := sha256.New()
	for _, e := range entries {
		fmt.Fprintf(h, "%s|%s|%s\n", e.Direction, e.Message, e.Verdict)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ExtractEntries 从证明步骤中提取契约矩阵条目（仅消息级结论）。
func ExtractEntries(steps []model.ProofStep) []model.ContractEntry {
	var entries []model.ContractEntry
	seen := make(map[string]bool)
	for _, s := range steps {
		if s.Message == "" || s.Direction == "" {
			continue
		}
		key := s.Direction + "|" + s.Message + "|" + s.Verdict
		if seen[key] {
			continue
		}
		seen[key] = true
		entries = append(entries, model.ContractEntry{
			Direction: s.Direction,
			Message:   s.Message,
			Verdict:   s.Verdict,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Direction != entries[j].Direction {
			return entries[i].Direction < entries[j].Direction
		}
		return entries[i].Message < entries[j].Message
	})
	return entries
}

func sortedMsgNames(msgs []model.Message) []string {
	names := make([]string, 0, len(msgs))
	for _, m := range msgs {
		names = append(names, m.Name)
	}
	sort.Strings(names)
	return names
}

func sortedCaps(caps []string) []string {
	out := append([]string(nil), caps...)
	sort.Strings(out)
	return out
}
