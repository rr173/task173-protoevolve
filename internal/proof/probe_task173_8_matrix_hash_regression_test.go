package proof

import (
	"testing"

	"task173-protoevolve/internal/model"
)

func TestBug08_MatrixHashIncludesVerdict(t *testing.T) {
	a := []model.ContractEntry{{Direction: "c2s", Message: "hello", Verdict: model.ProofCompatible}}
	b := []model.ContractEntry{{Direction: "c2s", Message: "hello", Verdict: model.ProofIncompatible}}
	if HashContractMatrix(a) == HashContractMatrix(b) {
		t.Fatal("不同结论的契约矩阵必须产生不同哈希")
	}
}
