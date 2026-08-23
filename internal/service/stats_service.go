package service

import (
	"task173-protoevolve/internal/diff"
	"task173-protoevolve/internal/model"
)

// DiffVersions 比较两个版本的消息与字段差异。
func (s *Service) DiffVersions(versionA, versionB int64) ([]model.DiffEntry, error) {
	va, err := s.Protocols.GetVersion(versionA)
	if err != nil {
		return nil, err
	}
	vb, err := s.Protocols.GetVersion(versionB)
	if err != nil {
		return nil, err
	}
	if va.ProtocolID != vb.ProtocolID {
		return nil, model.NewInvalid("两个版本不属于同一协议")
	}
	msgA, err := s.Messages.ListMessages(versionA)
	if err != nil {
		return nil, err
	}
	msgB, err := s.Messages.ListMessages(versionB)
	if err != nil {
		return nil, err
	}
	fieldsA := make(map[int64][]model.Field)
	for _, m := range msgA {
		fields, err := s.Messages.ListFields(m.ID)
		if err != nil {
			return nil, err
		}
		fieldsA[m.ID] = fields
	}
	fieldsB := make(map[int64][]model.Field)
	for _, m := range msgB {
		fields, err := s.Messages.ListFields(m.ID)
		if err != nil {
			return nil, err
		}
		fieldsB[m.ID] = fields
	}
	return diff.Compute(msgA, fieldsA, msgB, fieldsB), nil
}

// Stats 返回服务自检统计。
func (s *Service) Stats() map[string]any {
	protocols, _ := s.Protocols.ListProtocols()
	proofs, _ := s.Proofs.ListProofs(0)
	contracts, _ := s.Contracts.ListContracts(0)
	return map[string]any{
		"protocols": len(protocols),
		"proofs":    len(proofs),
		"contracts": len(contracts),
	}
}
