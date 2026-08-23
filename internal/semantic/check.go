// Package semantic 展开消息方向的字段读写约束，判定单字段兼容性。
package semantic

import (
	"fmt"

	"task173-protoevolve/internal/model"
)

// FieldCheck 是对单个字段在某个方向上的检查结论。
type FieldCheck struct {
	Direction string // c2s 或 s2c
	Message   string
	FieldRef  string // "字段号(名称)"
	Verdict   string // compatible / degrade / incompatible
	Reason    string
}

// WorstVerdict 返回三个结论中更严重的一个。
func WorstVerdict(a, b string) string {
	rank := map[string]int{
		model.ProofCompatible:   0,
		model.ProofDegrade:      1,
		model.ProofIncompatible: 2,
	}
	if rank[a] >= rank[b] {
		return a
	}
	return b
}

// 类型兼容矩阵：发送方类型 -> 接收方可接受类型集合。
// 整型遵循数值拓宽规则：窄整型可写入更宽的同号整型而无损
// （int32->int64、uint32->uint64/int64、sint32->int64 等）。
var typeAcceptable = map[string]map[string]bool{
	"int32":  {"int32": true, "int64": true, "double": true, "float": true},
	"int64":  {"int64": true, "double": true},
	"uint32": {"uint32": true, "uint64": true, "int64": true, "double": true},
	"uint64": {"uint64": true, "double": true},
	"sint32": {"sint32": true, "int32": true, "int64": true},
	"sint64": {"sint64": true, "int64": true},
	"bool":   {"bool": true},
	"enum":   {"enum": true, "int32": true, "int64": true},
	"string": {"string": true, "bytes": true},
	"bytes":  {"bytes": true},
	"double": {"double": true, "float": true},
	"float":  {"float": true, "double": true},
	"message": {"message": true},
}

// TypeCompatible 判断发送方类型能否被接收方接受。
func TypeCompatible(senderType, receiverType string) bool {
	accepts, ok := typeAcceptable[senderType]
	if !ok {
		return senderType == receiverType
	}
	return accepts[receiverType]
}

// CheckFieldReadWrite 对一条消息的某个方向做字段读写约束展开。
// sender 与 receiver 是同一消息在两个版本中的字段集合（按字段号索引）。
// direction 说明消息流动方向；rejectUnknown 表示接收方拒绝未知字段。
func CheckFieldReadWrite(direction, messageName string, sender, receiver map[int]*model.Field, rejectUnknown bool) []FieldCheck {
	var checks []FieldCheck
	// 发送方每个字段：接收方是否认识、类型是否可接受。
	for num, sf := range sender {
		rf, ok := receiver[num]
		if !ok {
			switch sf.Semantics {
			case model.FieldReserved:
				checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofCompatible, "保留字段不参与传输"})
			case model.FieldDeprecated:
				checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofCompatible, "弃用字段不再发送"})
			case model.FieldRequired:
				if sf.HasDefault {
					checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofDegrade,
						"必需字段在接收方缺失，依赖默认值降级"})
				} else if rejectUnknown {
					checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofIncompatible,
						"必需字段在接收方缺失且无默认值，接收方拒绝未知字段"})
				} else {
					checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofIncompatible,
						"必需字段在接收方缺失且无默认值"})
				}
			default: // added / optional
				if rejectUnknown {
					checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofDegrade,
						"可选字段在接收方缺失，接收方拒绝未知字段，需降级为忽略"})
				} else {
					checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofCompatible,
						"未知可选字段被接收方忽略"})
				}
			}
			continue
		}
		// 双方都认识该字段号：检查类型与保留语义。
		if !TypeCompatible(sf.Type, rf.Type) {
			checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofIncompatible,
				fmt.Sprintf("类型不兼容: %s 不能写入 %s", sf.Type, rf.Type)})
			continue
		}
		if rf.Semantics == model.FieldReserved && sf.Semantics != model.FieldReserved {
			checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofIncompatible,
				"接收方已将字段号 "+itoa(num)+" 保留，禁止写入"})
			continue
		}
		checks = append(checks, FieldCheck{direction, messageName, ref(sf), model.ProofCompatible,
			"字段号 "+itoa(num)+" 双方一致，类型兼容"})
	}
	// 接收方特有字段：发送方是否遗漏其必需字段。
	for num, rf := range receiver {
		if _, ok := sender[num]; ok {
			continue
		}
		switch rf.Semantics {
		case model.FieldRequired:
			if rf.HasDefault {
				checks = append(checks, FieldCheck{direction, messageName, ref(rf), model.ProofDegrade,
					"发送方未提供必需字段，接收方用默认值补齐"})
			} else {
				checks = append(checks, FieldCheck{direction, messageName, ref(rf), model.ProofIncompatible,
					"发送方未提供必需字段且无默认值"})
			}
		case model.FieldReserved, model.FieldDeprecated:
			checks = append(checks, FieldCheck{direction, messageName, ref(rf), model.ProofCompatible,
				"保留/弃用字段无需发送方提供"})
		default:
			checks = append(checks, FieldCheck{direction, messageName, ref(rf), model.ProofCompatible,
				"可选字段缺省不发送，接收方容忍"})
		}
	}
	return checks
}

// MergeChecks 汇总字段检查结论。
func MergeChecks(checks []FieldCheck) (verdict string, problems []FieldCheck) {
	verdict = model.ProofCompatible
	for _, c := range checks {
		verdict = WorstVerdict(verdict, c.Verdict)
		if c.Verdict != model.ProofCompatible {
			problems = append(problems, c)
		}
	}
	return verdict, problems
}

func ref(f *model.Field) string {
	return fmt.Sprintf("%d(%s)", f.Number, f.Name)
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
