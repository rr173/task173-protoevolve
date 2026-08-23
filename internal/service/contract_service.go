package service

import (
	"task173-protoevolve/internal/contract"
	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/proof"
)

// CreateContract 基于证明冻结发布契约。
func (s *Service) CreateContract(protocolID int64, name string, proofID int64) (*model.Contract, error) {
	p, err := s.Proofs.GetProof(proofID)
	if err != nil {
		return nil, err
	}
	if p.ProtocolID != protocolID {
		return nil, model.NewInvalid("证明不属于该协议")
	}
	ok, reason := contract.FreezePolicy(p.Status)
	if !ok {
		return nil, model.NewInvalid("无法冻结契约: %s", reason)
	}
	steps, err := s.Proofs.ListProofSteps(proofID)
	if err != nil {
		return nil, err
	}
	entries := contract.BuildEntries(steps)
	if len(entries) == 0 {
		return nil, model.NewInvalid("证明不包含可冻结的矩阵条目")
	}
	// 版本与能力哈希。
	clientEndpoint, err := s.Caps.GetEndpoint(p.ClientEndpointID)
	if err != nil {
		return nil, err
	}
	serverEndpoint, err := s.Caps.GetEndpoint(p.ServerEndpointID)
	if err != nil {
		return nil, err
	}
	clientVersion, err := s.Protocols.ResolveVersion(protocolID,
		clientEndpoint.MinMajor, clientEndpoint.MinMinor, clientEndpoint.MaxMajor, clientEndpoint.MaxMinor)
	if err != nil {
		return nil, err
	}
	serverVersion, err := s.Protocols.ResolveVersion(protocolID,
		serverEndpoint.MinMajor, serverEndpoint.MinMinor, serverEndpoint.MaxMajor, serverEndpoint.MaxMinor)
	if err != nil {
		return nil, err
	}
	clientMsgs, _ := s.Messages.ListMessages(clientVersion.ID)
	serverMsgs, _ := s.Messages.ListMessages(serverVersion.ID)
	versionHash := proof.HashInputs(clientVersion, serverVersion, clientMsgs, serverMsgs,
		clientEndpoint.Capabilities, serverEndpoint.Capabilities)
	matrixHash := proof.HashContractMatrix(entries)
	c := &model.Contract{
		ProtocolID:     protocolID,
		Name:           name,
		MatrixHash:     matrixHash,
		VersionHash:    versionHash,
		CapabilityHash: versionHash,
		ProofID:        proofID,
	}
	if err := s.Contracts.CreateContract(c, entries); err != nil {
		return nil, err
	}
	return c, nil
}

// FreezeContract 冻结契约。
func (s *Service) FreezeContract(contractID int64) (*model.Contract, error) {
	return s.Contracts.FreezeContract(contractID)
}

// GetContract 查询契约。
func (s *Service) GetContract(id int64) (*model.Contract, error) {
	return s.Contracts.GetContract(id)
}

// ListContracts 列出协议契约。
func (s *Service) ListContracts(protocolID int64) ([]model.Contract, error) {
	return s.Contracts.ListContracts(protocolID)
}

// ListContractEntries 列出契约矩阵条目。
func (s *Service) ListContractEntries(contractID int64) ([]model.ContractEntry, error) {
	return s.Contracts.ListContractEntries(contractID)
}

// SupersedeContract 用新契约替代旧契约（派生新矩阵）。
func (s *Service) SupersedeContract(oldContractID int64, name string, newProofID int64) (*model.Contract, error) {
	old, err := s.Contracts.GetContract(oldContractID)
	if err != nil {
		return nil, err
	}
	if err := contract.ValidateSupersede(old); err != nil {
		return nil, err
	}
	nc, err := s.CreateContract(old.ProtocolID, name, newProofID)
	if err != nil {
		return nil, err
	}
	if err := s.Contracts.SupersedeContract(oldContractID, nc.ID); err != nil {
		return nil, err
	}
	return nc, nil
}
