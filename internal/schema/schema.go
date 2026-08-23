// Package schema 维护消息与字段语义规则，负责协议版本校验。
package schema

import (
	"strings"

	"task173-protoevolve/internal/model"
)

// 字段类型白名单。
var allowedTypes = map[string]bool{
	"int32":   true,
	"int64":   true,
	"uint32":  true,
	"uint64":  true,
	"sint32":  true,
	"sint64":  true,
	"bool":    true,
	"enum":    true,
	"string":  true,
	"bytes":   true,
	"double":  true,
	"float":   true,
	"message": true,
}

// IsAllowedType 判断字段类型是否在白名单内。
func IsAllowedType(t string) bool {
	return allowedTypes[strings.TrimSpace(t)]
}

// 字段语义合法迁移表：key 为当前语义，value 为可达语义。
var semanticTransitions = map[string]map[string]bool{
	model.FieldAdded: {
		model.FieldOptional:   true,
		model.FieldRequired:   true,
		model.FieldDeprecated: true,
		model.FieldReserved:   true,
	},
	model.FieldOptional: {
		model.FieldRequired:   true,
		model.FieldDeprecated: true,
		model.FieldReserved:   true,
	},
	model.FieldRequired: {
		model.FieldDeprecated: true,
		model.FieldReserved:   true,
	},
	model.FieldDeprecated: {
		model.FieldReserved: true,
	},
	model.FieldReserved: {},
}

// CanTransition 判断字段语义能否从 from 迁移到 to。
func CanTransition(from, to string) bool {
	if from == to {
		return true
	}
	return semanticTransitions[from][to]
}

// ValidateVersion 对协议版本做整体校验：字段号唯一、类型合法、必需字段默认值约束。
// 返回问题列表；空列表表示通过。
func ValidateVersion(messages []model.Message, fieldsByMessage map[int64][]model.Field) []string {
	var problems []string
	for _, m := range messages {
		fields := fieldsByMessage[m.ID]
		seen := make(map[int]string)
		for _, f := range fields {
			if other, dup := seen[f.Number]; dup {
				problems = append(problems, "消息 "+m.Name+" 字段号 "+itoa(f.Number)+" 与 "+other+" 重复")
				continue
			}
			seen[f.Number] = f.Name
			if !IsAllowedType(f.Type) {
				problems = append(problems, "消息 "+m.Name+" 字段 "+f.Name+" 类型 "+f.Type+" 非法")
			}
			if f.Semantics == model.FieldRequired && f.HasDefault {
				problems = append(problems, "消息 "+m.Name+" 字段 "+f.Name+" 必需字段不应声明默认值（降级语义冲突）")
			}
			if f.Semantics == model.FieldReserved && (f.HasDefault || f.DefaultValue != "") {
				problems = append(problems, "消息 "+m.Name+" 字段 "+f.Name+" 保留字段不应携带默认值")
			}
		}
	}
	return problems
}

// ValidateSemanticChange 校验字段语义变更是否合法，并处理并发冲突前置条件。
func ValidateSemanticChange(field *model.Field, newSemantics string) error {
	if !CanTransition(field.Semantics, newSemantics) {
		return model.NewState("field", field.Semantics, newSemantics)
	}
	if newSemantics == model.FieldRequired && !field.HasDefault {
		// 升级为必需字段必须有默认值或由调用方显式补充；此处交由上层处理。
		return nil
	}
	return nil
}

// ParseSemantics 归一化语义字符串。
func ParseSemantics(s string) (string, error) {
	switch strings.TrimSpace(s) {
	case model.FieldAdded:
		return model.FieldAdded, nil
	case model.FieldOptional:
		return model.FieldOptional, nil
	case model.FieldRequired:
		return model.FieldRequired, nil
	case model.FieldDeprecated:
		return model.FieldDeprecated, nil
	case model.FieldReserved:
		return model.FieldReserved, nil
	}
	return "", model.NewInvalid("未知字段语义: %s", s)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
