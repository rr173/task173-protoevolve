// Package contract 冻结兼容矩阵为发布契约，处理派生与替代。
package contract

import (
	"task173-protoevolve/internal/model"
)

// FreezePolicy 描述哪些结论可以被冻结为发布契约。
func FreezePolicy(verdict string) (bool, string) {
	switch verdict {
	case model.ProofCompatible:
		return true, "证明完全兼容，可冻结"
	case model.ProofDegrade:
		return true, "证明需降级但可互通，审查通过后冻结"
	default:
		return false, "证明不兼容，禁止冻结为发布契约"
	}
}

// ValidateSupersede 校验旧契约是否允许被派生替代。
func ValidateSupersede(old *model.Contract) error {
	if old.Status == model.ContractSuperseded {
		return model.NewConflict("契约 %d 已被替代，不能再次派生", old.ID)
	}
	if old.Status != model.ContractDraft && old.Status != model.ContractFrozen {
		return model.NewState("contract", old.Status, model.ContractSuperseded)
	}
	return nil
}

// CanonicalName 生成契约规范名：base-<序号>。
func CanonicalName(base string, seq int) string {
	return base + "-" + itoa(seq)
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
