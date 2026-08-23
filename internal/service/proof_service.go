package service

import (
	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/negotiation"
	"task173-protoevolve/internal/proof"
)

// CreateProof 解析两端点版本后执行兼容性证明。
func (s *Service) CreateProof(protocolID, clientEndpointID, serverEndpointID int64) (*model.Proof, error) {
	client, err := s.Caps.GetEndpoint(clientEndpointID)
	if err != nil {
		return nil, err
	}
	server, err := s.Caps.GetEndpoint(serverEndpointID)
	if err != nil {
		return nil, err
	}
	if client.ProtocolID != protocolID || server.ProtocolID != protocolID {
		return nil, model.NewInvalid("端点不属于该协议")
	}
	if client.Role != model.RoleClient || server.Role != model.RoleServer {
		return nil, model.NewInvalid("clientEndpoint 必须为 client，serverEndpoint 必须为 server")
	}
	clientVersion, err := s.Protocols.ResolveVersion(protocolID, client.MinMajor, client.MinMinor, client.MaxMajor, client.MaxMinor)
	if err != nil {
		return nil, model.NewInvalid("客户端版本区间无可解析版本: %s", err.Error())
	}
	serverVersion, err := s.Protocols.ResolveVersion(protocolID, server.MinMajor, server.MinMinor, server.MaxMajor, server.MaxMinor)
	if err != nil {
		return nil, model.NewInvalid("服务端版本区间无可解析版本: %s", err.Error())
	}
	p := &model.Proof{
		ProtocolID:       protocolID,
		ClientEndpointID: clientEndpointID,
		ServerEndpointID: serverEndpointID,
	}
	if err := s.Proofs.CreateProof(p); err != nil {
		return nil, err
	}
	// 组装输入并执行证明。
	clientMessages, err := s.Messages.ListMessages(clientVersion.ID)
	if err != nil {
		return nil, err
	}
	serverMessages, err := s.Messages.ListMessages(serverVersion.ID)
	if err != nil {
		return nil, err
	}
	fieldsByMsg := make(map[int64][]model.Field)
	for _, m := range clientMessages {
		fields, err := s.Messages.ListFields(m.ID)
		if err != nil {
			return nil, err
		}
		fieldsByMsg[m.ID] = fields
	}
	for _, m := range serverMessages {
		fields, err := s.Messages.ListFields(m.ID)
		if err != nil {
			return nil, err
		}
		fieldsByMsg[m.ID] = fields
	}
	allCaps := make([]model.Capability, 0)
	clientCaps := append([]string(nil), client.Capabilities...)
	serverCaps := append([]string(nil), server.Capabilities...)
	// 补充版本自身声明的能力（若端点未显式列出）。
	clientVersionCaps, err := s.Caps.ListVersionCapabilityNames(clientVersion.ID)
	if err != nil {
		return nil, err
	}
	serverVersionCaps, err := s.Caps.ListVersionCapabilityNames(serverVersion.ID)
	if err != nil {
		return nil, err
	}
	clientCaps = negotiation.MergeVersionCapabilities(clientCaps, clientVersionCaps)
	serverCaps = negotiation.MergeVersionCapabilities(serverCaps, serverVersionCaps)
	allCapRows, err := s.Caps.ListCapabilities(clientVersion.ID)
	if err != nil {
		return nil, err
	}
	serverCapRows, err := s.Caps.ListCapabilities(serverVersion.ID)
	if err != nil {
		return nil, err
	}
	allCaps = append(allCaps, allCapRows...)
	allCaps = append(allCaps, serverCapRows...)
	exclusive := negotiation.DetectExclusiveRules(allCaps)

	in := &proof.Input{
		ClientVersion:   clientVersion,
		ServerVersion:   serverVersion,
		ClientMessages:  clientMessages,
		ServerMessages:  serverMessages,
		FieldsByMessage: fieldsByMsg,
		ClientCaps:      clientCaps,
		ServerCaps:      serverCaps,
		ExclusiveRules:  exclusive,
		ClientReject:    client.RejectUnknown,
		ServerReject:    server.RejectUnknown,
	}
	out := proof.Run(in)
	p.Status = out.Verdict
	p.Summary = out.Summary
	if err := s.Proofs.CompleteProof(p, out.Steps); err != nil {
		return nil, err
	}
	return p, nil
}

// GetProof 查询证明。
func (s *Service) GetProof(id int64) (*model.Proof, error) {
	return s.Proofs.GetProof(id)
}

// ListProofs 列出协议证明。
func (s *Service) ListProofs(protocolID int64) ([]model.Proof, error) {
	return s.Proofs.ListProofs(protocolID)
}

// ListProofSteps 查询证明步骤。
func (s *Service) ListProofSteps(proofID int64) ([]model.ProofStep, error) {
	return s.Proofs.ListProofSteps(proofID)
}
