package service

import (
	"time"

	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/schema"
)

// CreateProtocol 创建协议。
func (s *Service) CreateProtocol(name, description, owner string) (*model.Protocol, error) {
	if name == "" {
		return nil, model.NewInvalid("协议名称不能为空")
	}
	p := &model.Protocol{Name: name, Description: description, Owner: owner}
	if err := s.Protocols.CreateProtocol(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetProtocol 查询协议。
func (s *Service) GetProtocol(id int64) (*model.Protocol, error) {
	return s.Protocols.GetProtocol(id)
}

// ListProtocols 列出全部协议。
func (s *Service) ListProtocols() ([]model.Protocol, error) {
	return s.Protocols.ListProtocols()
}

// CreateVersion 创建协议版本。
func (s *Service) CreateVersion(protocolID int64, major, minor, patch int) (*model.ProtocolVersion, error) {
	if _, err := s.Protocols.GetProtocol(protocolID); err != nil {
		return nil, err
	}
	if major < 0 || minor < 0 || patch < 0 {
		return nil, model.NewInvalid("版本号不能为负")
	}
	v := &model.ProtocolVersion{ProtocolID: protocolID, Major: major, Minor: minor, Patch: patch}
	if err := s.Protocols.CreateVersion(v); err != nil {
		return nil, err
	}
	return v, nil
}

// GetVersion 查询版本。
func (s *Service) GetVersion(id int64) (*model.ProtocolVersion, error) {
	return s.Protocols.GetVersion(id)
}

// ListVersions 列出协议版本。
func (s *Service) ListVersions(protocolID int64) ([]model.ProtocolVersion, error) {
	return s.Protocols.ListVersions(protocolID)
}

// ValidateVersion 校验版本：所有消息字段必须满足语义约束。
func (s *Service) ValidateVersion(versionID int64) (*model.ProtocolVersion, error) {
	v, err := s.Protocols.GetVersion(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionDraft && v.Status != model.VersionValidated {
		return nil, model.NewState("protocol_version", v.Status, model.VersionValidated)
	}
	messages, err := s.Messages.ListMessages(versionID)
	if err != nil {
		return nil, err
	}
	fieldsByMsg := make(map[int64][]model.Field)
	for _, m := range messages {
		fields, err := s.Messages.ListFields(m.ID)
		if err != nil {
			return nil, err
		}
		fieldsByMsg[m.ID] = fields
	}
	problems := schema.ValidateVersion(messages, fieldsByMsg)
	if len(problems) > 0 {
		return nil, model.NewInvalid("版本校验失败: %s", problems[0])
	}
	v.Status = model.VersionValidated
	now := time.Now().UTC()
	v.ValidatedAt = &now
	if err := s.Protocols.UpdateVersionStatus(v); err != nil {
		return nil, err
	}
	return v, nil
}

// PublishVersion 发布版本：必须已校验。
func (s *Service) PublishVersion(versionID int64) (*model.ProtocolVersion, error) {
	v, err := s.Protocols.GetVersion(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionValidated {
		return nil, model.NewState("protocol_version", v.Status, model.VersionPublished)
	}
	v.Status = model.VersionPublished
	now := time.Now().UTC()
	v.PublishedAt = &now
	if err := s.Protocols.UpdateVersionStatus(v); err != nil {
		return nil, err
	}
	return v, nil
}

// RetireVersion 废止版本：仅已发布版本可废止。
func (s *Service) RetireVersion(versionID int64) (*model.ProtocolVersion, error) {
	v, err := s.Protocols.GetVersion(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionPublished {
		return nil, model.NewState("protocol_version", v.Status, model.VersionRetired)
	}
	v.Status = model.VersionRetired
	now := time.Now().UTC()
	v.RetiredAt = &now
	if err := s.Protocols.UpdateVersionStatus(v); err != nil {
		return nil, err
	}
	return v, nil
}
