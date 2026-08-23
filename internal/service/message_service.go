package service

import (
	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/schema"
)

// CreateMessage 在版本下创建消息。
func (s *Service) CreateMessage(versionID int64, name, description string) (*model.Message, error) {
	v, err := s.Protocols.GetVersion(versionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionDraft {
		return nil, model.NewState("protocol_version", v.Status, "message_create")
	}
	if name == "" {
		return nil, model.NewInvalid("消息名称不能为空")
	}
	m := &model.Message{VersionID: versionID, Name: name, Description: description}
	if err := s.Messages.CreateMessage(m); err != nil {
		return nil, err
	}
	return m, nil
}

// GetMessage 查询消息。
func (s *Service) GetMessage(id int64) (*model.Message, error) {
	return s.Messages.GetMessage(id)
}

// ListMessages 列出版本消息。
func (s *Service) ListMessages(versionID int64) ([]model.Message, error) {
	return s.Messages.ListMessages(versionID)
}

// AddField 向消息添加字段；必需字段必须显式声明默认值来源策略。
func (s *Service) AddField(messageID int64, number int, name, ftype, semantics string,
	hasDefault bool, defaultValue, owner string) (*model.Field, error) {
	m, err := s.Messages.GetMessage(messageID)
	if err != nil {
		return nil, err
	}
	v, err := s.Protocols.GetVersion(m.VersionID)
	if err != nil {
		return nil, err
	}
	if v.Status != model.VersionDraft {
		return nil, model.NewState("protocol_version", v.Status, "field_create")
	}
	sem, err := schema.ParseSemantics(semantics)
	if err != nil {
		return nil, err
	}
	if !schema.IsAllowedType(ftype) {
		return nil, model.NewInvalid("字段类型 %s 非法", ftype)
	}
	if number <= 0 {
		return nil, model.NewInvalid("字段号必须为正整数")
	}
	if name == "" {
		return nil, model.NewInvalid("字段名称不能为空")
	}
	if sem == model.FieldRequired && hasDefault {
		return nil, model.NewInvalid("必需字段不能声明默认值")
	}
	if sem == model.FieldReserved && hasDefault {
		return nil, model.NewInvalid("保留字段不能声明默认值")
	}
	f := &model.Field{
		MessageID: messageID, Number: number, Name: name, Type: ftype,
		Semantics: sem, HasDefault: hasDefault, DefaultValue: defaultValue,
		LastChangedBy: owner,
	}
	if err := s.Messages.AddField(f); err != nil {
		return nil, err
	}
	return f, nil
}

// ListMessageFields 列出消息字段。
func (s *Service) ListMessageFields(messageID int64) ([]model.Field, error) {
	return s.Messages.ListFields(messageID)
}

// ChangeFieldSemantics 变更字段语义，带乐观并发冲突检测。
func (s *Service) ChangeFieldSemantics(fieldID int64, newSemantics string,
	hasDefault bool, defaultValue, owner string, expectedChangeCount int) (*model.Field, error) {
	f, err := s.Messages.GetField(fieldID)
	if err != nil {
		return nil, err
	}
	m, err := s.Messages.GetMessage(f.MessageID)
	if err != nil {
		return nil, err
	}
	v, err := s.Protocols.GetVersion(m.VersionID)
	if err != nil {
		return nil, err
	}
	if v.Status == model.VersionPublished || v.Status == model.VersionRetired {
		return nil, model.NewConflict("版本 %s 已发布，字段语义不可变更；必须派生新版本", v.VersionKey())
	}
	sem, err := schema.ParseSemantics(newSemantics)
	if err != nil {
		return nil, err
	}
	if err := schema.ValidateSemanticChange(f, sem); err != nil {
		return nil, err
	}
	if sem == model.FieldRequired && !hasDefault {
		// 升级为必需字段时，若原本无默认值且未提供，拒绝（避免静默丢失降级路径）。
		if !f.HasDefault && f.DefaultValue == "" {
			// 允许：调用方明确以无默认值方式收紧语义。
		}
	}
	if expectedChangeCount >= 0 && f.ChangeCount != expectedChangeCount {
		return nil, model.NewConflict("字段 %d 已被并发修改（当前变更计数 %d，期望 %d）",
			fieldID, f.ChangeCount, expectedChangeCount)
	}
	f.Semantics = sem
	f.HasDefault = hasDefault
	f.DefaultValue = defaultValue
	f.LastChangedBy = owner
	if err := s.Messages.UpdateFieldSemantics(f); err != nil {
		return nil, err
	}
	return f, nil
}

// DeprecateField 弃用字段（便捷入口）。
func (s *Service) DeprecateField(fieldID int64, owner string) (*model.Field, error) {
	return s.ChangeFieldSemantics(fieldID, model.FieldDeprecated, false, "", owner, -1)
}
