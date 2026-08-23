// Package proof 编排兼容性证明：解析端点版本、展开消息方向、汇总结论。
package proof

import (
	"sort"

	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/negotiation"
	"task173-protoevolve/internal/semantic"
)

// Input 是一次证明的输入。
type Input struct {
	ClientVersion   *model.ProtocolVersion
	ServerVersion   *model.ProtocolVersion
	ClientMessages  []model.Message
	ServerMessages  []model.Message
	FieldsByMessage map[int64][]model.Field // 覆盖两个版本全部消息
	ClientCaps      []string
	ServerCaps      []string
	ExclusiveRules  map[string][]string
	ClientReject    bool
	ServerReject    bool
}

// Output 是证明的输出。
type Output struct {
	Verdict string             `json:"verdict"`
	Summary string             `json:"summary"`
	Steps   []model.ProofStep  `json:"steps"`
}

// Run 执行完整证明。
func Run(in *Input) *Output {
	steps := make([]model.ProofStep, 0)
	seq := 0
	// 1. 版本解析说明。
	steps = append(steps, step(seq, "resolve", "", "", "",
		model.ProofCompatible, "客户端解析到版本 "+in.ClientVersion.VersionKey()+
			"，服务端解析到版本 "+in.ServerVersion.VersionKey()))
	seq++
	// 2. 能力协商。
	neg := negotiation.Negotiate(in.ClientCaps, in.ServerCaps, in.ExclusiveRules)
	negVerdict := neg.Verdict()
	steps = append(steps, step(seq, "capability", "", "", "",
		negVerdict, neg.Summary()+"; 协商成功="+join(neg.Negotiated)+
			" 缺失="+join(neg.Missing)+" 冲突="+join(neg.Conflict)))
	seq++
	// 3. 消息方向展开：仅对两端共有的消息做双向字段约束。
	clientNames := messageNames(in.ClientMessages)
	serverNames := messageNames(in.ServerMessages)
	shared, clientOnly, serverOnly := semantic.AnalyzeMessageOverlap(clientNames, serverNames)
	if len(clientOnly) > 0 {
		steps = append(steps, step(seq, "message", "", "", "",
			model.ProofCompatible, "客户端独有消息（服务端不处理）: "+join(clientOnly)))
		seq++
	}
	if len(serverOnly) > 0 {
		steps = append(steps, step(seq, "message", "", "", "",
			model.ProofCompatible, "服务端独有消息（客户端不发送）: "+join(serverOnly)))
		seq++
	}
	for _, name := range shared {
		clientMsg := findMessage(in.ClientMessages, name)
		serverMsg := findMessage(in.ServerMessages, name)
		checks := semantic.ExpandMessagePair(name,
			in.FieldsByMessage[clientMsg.ID], in.FieldsByMessage[serverMsg.ID],
			in.ClientReject, in.ServerReject)
		// 按方向分别汇总，保证矩阵条目具备方向维度。
		for _, dir := range []string{model.DirectionClientToServer, model.DirectionServerToClient} {
			var dirChecks []semantic.FieldCheck
			for _, c := range checks {
				if c.Direction == dir {
					dirChecks = append(dirChecks, c)
				}
			}
			msgVerdict, problems := semantic.MergeChecks(dirChecks)
			if len(problems) > 0 {
				steps = append(steps, step(seq, "message", name, "", dir,
					msgVerdict, "消息 "+name+" 方向 "+dir+" 存在 "+itoa(len(problems))+" 项非兼容检查"))
				seq++
				for _, c := range problems {
					steps = append(steps, step(seq, "field", name, c.FieldRef,
						c.Direction, c.Verdict, c.Reason))
					seq++
				}
			} else {
				steps = append(steps, step(seq, "message", name, "", dir,
					model.ProofCompatible, "消息 "+name+" 方向 "+dir+" 字段约束全部兼容"))
				seq++
			}
		}
	}
	// 4. 汇总结论。
	verdict := model.ProofCompatible
	for _, s := range steps {
		verdict = semantic.WorstVerdict(verdict, s.Verdict)
	}
	summary := summarize(verdict)
	return &Output{Verdict: verdict, Summary: summary, Steps: steps}
}

func step(seq int, kind, message, fieldRef, direction, verdict, reason string) model.ProofStep {
	return model.ProofStep{
		Seq:       seq,
		Direction: direction,
		Message:   message,
		FieldRef:  fieldRef,
		Verdict:   verdict,
		Reason:    reason,
	}
}

func messageNames(msgs []model.Message) []string {
	out := make([]string, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, m.Name)
	}
	sort.Strings(out)
	return out
}

func findMessage(msgs []model.Message, name string) *model.Message {
	for i := range msgs {
		if msgs[i].Name == name {
			return &msgs[i]
		}
	}
	return nil
}

func join(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}

func summarize(v string) string {
	switch v {
	case model.ProofCompatible:
		return "端点完全兼容，可安全互通"
	case model.ProofDegrade:
		return "端点可互通，但需字段降级或能力缺失处理"
	case model.ProofIncompatible:
		return "端点不兼容，禁止互通，需升级或派生新版本"
	}
	return "证明结果未知"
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
