// Package service 编排存储、语义、协商、证明与契约各业务包。
package service

import (
	"task173-protoevolve/internal/store"
)

// Service 聚合全部仓储并提供编排方法。
type Service struct {
	Protocols *store.ProtocolRepo
	Messages  *store.MessageRepo
	Caps      *store.CapabilityRepo
	Proofs    *store.ProofRepo
	Contracts *store.ContractRepo
}

// New 基于 Store 构造 Service。
func New(s *store.Store) *Service {
	db := s.DB()
	return &Service{
		Protocols: store.NewProtocolRepo(db),
		Messages:  store.NewMessageRepo(db),
		Caps:      store.NewCapabilityRepo(db),
		Proofs:    store.NewProofRepo(db),
		Contracts: store.NewContractRepo(db),
	}
}
