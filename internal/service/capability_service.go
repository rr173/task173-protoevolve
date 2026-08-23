package service

import (
	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/negotiation"
)

// DeclareCapability 声明版本能力。
func (s *Service) DeclareCapability(versionID int64, name, description, exclusiveKey string) (*model.Capability, error) {
	v, err := s.Protocols.GetVersion(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionDraft && v.Status != model.VersionValidated {
		return nil, model.NewState("protocol_version", v.Status, "capability_create")
	}
	if name == "" {
		return nil, model.NewInvalid("能力名称不能为空")
	}
	c := &model.Capability{
		VersionID: versionID, Name: name, Description: description,
		ExclusiveKey: exclusiveKey,
	}
	if err := s.Caps.CreateCapability(c); err != nil {
		return nil, err
	}
	return c, nil
}

// ListCapabilities 列出版本能力。
func (s *Service) ListCapabilities(versionID int64) ([]model.Capability, error) {
	return s.Caps.ListCapabilities(versionID)
}

// CreateEndpoint 登记端点声明。
func (s *Service) CreateEndpoint(protocolID int64, name, role string,
	minMajor, minMinor, maxMajor, maxMinor int, rejectUnknown bool, caps []string) (*model.EndpointDecl, error) {
	if _, err := s.Protocols.GetProtocol(protocolID); err != nil {
		return nil, err
	}
	if role != model.RoleClient && role != model.RoleServer {
		return nil, model.NewInvalid("端点角色必须为 client 或 server")
	}
	if err := negotiation.CheckEndpointVersions(minMajor, minMinor, maxMajor, maxMinor); err != nil {
		return nil, err
	}
	e := &model.EndpointDecl{
		ProtocolID: protocolID, Name: name, Role: role,
		MinMajor: minMajor, MinMinor: minMinor, MaxMajor: maxMajor, MaxMinor: maxMinor,
		RejectUnknown: rejectUnknown,
		Capabilities:  negotiation.NormalizeCapabilities(caps),
	}
	if err := s.Caps.CreateEndpoint(e); err != nil {
		return nil, err
	}
	return e, nil
}

// GetEndpoint 查询端点。
func (s *Service) GetEndpoint(id int64) (*model.EndpointDecl, error) {
	return s.Caps.GetEndpoint(id)
}

// ListEndpoints 列出协议端点。
func (s *Service) ListEndpoints(protocolID int64) ([]model.EndpointDecl, error) {
	return s.Caps.ListEndpoints(protocolID)
}
