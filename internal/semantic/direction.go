package semantic

import (
	"sort"

	"task173-protoevolve/internal/model"
)

// DirectionSpec 描述一次方向展开的输入。
type DirectionSpec struct {
	Direction    string
	MessageName  string
	Sender       map[int]*model.Field
	Receiver     map[int]*model.Field
	RejectUnknown bool
}

// ExpandMessagePair 对同一消息的两个方向（c2s、s2c）分别展开读写约束。
// 返回全部字段检查；若消息只在单端存在，则以空集合补齐并标记。
func ExpandMessagePair(msgName string, clientFields, serverFields []model.Field, clientReject, serverReject bool) []FieldCheck {
	clientIdx := indexFields(clientFields)
	serverIdx := indexFields(serverFields)
	var checks []FieldCheck
	// client -> server：客户端写，服务端读。
	checks = append(checks, CheckFieldReadWrite(model.DirectionClientToServer, msgName,
		clientIdx, serverIdx, serverReject)...)
	// server -> client：服务端写，客户端读。
	checks = append(checks, CheckFieldReadWrite(model.DirectionServerToClient, msgName,
		serverIdx, clientIdx, clientReject)...)
	return checks
}

// AnalyzeMessageOverlap 找出两个版本中共享的消息名集合。
func AnalyzeMessageOverlap(clientMessages, serverMessages []string) (shared, clientOnly, serverOnly []string) {
	clientSet := make(map[string]bool)
	for _, m := range clientMessages {
		clientSet[m] = true
	}
	serverSet := make(map[string]bool)
	for _, m := range serverMessages {
		serverSet[m] = true
	}
	for _, m := range clientMessages {
		if serverSet[m] {
			shared = append(shared, m)
		} else {
			clientOnly = append(clientOnly, m)
		}
	}
	for _, m := range serverMessages {
		if !clientSet[m] {
			serverOnly = append(serverOnly, m)
		}
	}
	sort.Strings(shared)
	sort.Strings(clientOnly)
	sort.Strings(serverOnly)
	return shared, clientOnly, serverOnly
}

// RequireMessageBothSides 判断消息是否需要两端都出现才参与展开；
// 单端消息（clientOnly/serverOnly）在宽松模式下被忽略。
func RequireMessageBothSides(onlyIn string) bool {
	return onlyIn == ""
}

func indexFields(fields []model.Field) map[int]*model.Field {
	out := make(map[int]*model.Field, len(fields))
	for i := range fields {
		f := fields[i]
		out[f.Number] = &f
	}
	return out
}
