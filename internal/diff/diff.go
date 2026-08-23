// Package diff 计算两个协议版本之间的元素差异。
package diff

import (
	"sort"

	"task173-protoevolve/internal/model"
)

// Compute 计算客户端版本与服务端版本之间的差异条目。
func Compute(clientMsgs []model.Message, clientFields map[int64][]model.Field,
	serverMsgs []model.Message, serverFields map[int64][]model.Field) []model.DiffEntry {
	var out []model.DiffEntry
	clientNames := msgNames(clientMsgs)
	serverNames := msgNames(serverMsgs)
	clientSet := toSet(clientNames)
	serverSet := toSet(serverNames)
	// 消息级差异。
	for _, name := range clientNames {
		if !serverSet[name] {
			out = append(out, model.DiffEntry{Kind: "message", Element: name, Change: "removed", Detail: "服务端版本不再包含该消息"})
		}
	}
	for _, name := range serverNames {
		if !clientSet[name] {
			out = append(out, model.DiffEntry{Kind: "message", Element: name, Change: "added", Detail: "服务端版本新增该消息"})
		}
	}
	// 字段级差异（共享消息）。
	shared := intersect(clientNames, serverNames)
	for _, name := range shared {
		cf := fieldsByName(clientMsgs, clientFields, name)
		sf := fieldsByName(serverMsgs, serverFields, name)
		out = append(out, diffFields(name, cf, sf)...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Element < out[j].Element
	})
	return out
}

func diffFields(msg string, client, server []model.Field) []model.DiffEntry {
	var out []model.DiffEntry
	clientIdx := make(map[int]model.Field)
	for _, f := range client {
		clientIdx[f.Number] = f
	}
	serverIdx := make(map[int]model.Field)
	for _, f := range server {
		serverIdx[f.Number] = f
	}
	for num, cf := range clientIdx {
		sf, ok := serverIdx[num]
		if !ok {
			out = append(out, model.DiffEntry{Kind: "field", Element: msg + "." + cf.Name,
				Change: "removed", Detail: "字段号 " + itoa(num) + " 在服务端版本中不存在"})
			continue
		}
		if cf.Semantics != sf.Semantics {
			out = append(out, model.DiffEntry{Kind: "field", Element: msg + "." + cf.Name,
				Change: "semantics", Detail: "语义从 " + cf.Semantics + " 变为 " + sf.Semantics})
		}
		if cf.Type != sf.Type {
			out = append(out, model.DiffEntry{Kind: "field", Element: msg + "." + cf.Name,
				Change: "semantics", Detail: "类型从 " + cf.Type + " 变为 " + sf.Type})
		}
	}
	for num, sf := range serverIdx {
		if _, ok := clientIdx[num]; !ok {
			out = append(out, model.DiffEntry{Kind: "field", Element: msg + "." + sf.Name,
				Change: "added", Detail: "字段号 " + itoa(num) + " 在服务端版本中新增"})
		}
	}
	return out
}

func msgNames(msgs []model.Message) []string {
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, m.Name)
	}
	return out
}

func toSet(items []string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, s := range items {
		out[s] = true
	}
	return out
}

func intersect(a, b []string) []string {
	set := toSet(b)
	var out []string
	for _, s := range a {
		if set[s] {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func fieldsByName(msgs []model.Message, fields map[int64][]model.Field, name string) []model.Field {
	for _, m := range msgs {
		if m.Name == name {
			return fields[m.ID]
		}
	}
	return nil
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
