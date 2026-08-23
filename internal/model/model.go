// Package model 定义开放协议演进兼容性证明服务的核心实体、状态与错误。
package model

import "time"

// 协议版本状态机：草拟 -> 已校验 -> 已发布 -> 已废止。
const (
	VersionDraft     = "draft"
	VersionValidated = "validated"
	VersionPublished = "published"
	VersionRetired   = "retired"
)

// 字段语义：新增、可选、必需、弃用、保留。
const (
	FieldAdded      = "added"
	FieldOptional   = "optional"
	FieldRequired   = "required"
	FieldDeprecated = "deprecated"
	FieldReserved   = "reserved"
)

// 能力状态：声明、协商成功、缺失、冲突。
const (
	CapDeclared    = "declared"
	CapNegotiated  = "negotiated"
	CapMissing     = "missing"
	CapConflict    = "conflict"
)

// 证明结论：待计算、兼容、需降级、不兼容。
const (
	ProofPending     = "pending"
	ProofCompatible  = "compatible"
	ProofDegrade     = "degrade"
	ProofIncompatible = "incompatible"
)

// 契约状态：草案、已冻结、已替代。
const (
	ContractDraft      = "draft"
	ContractFrozen     = "frozen"
	ContractSuperseded = "superseded"
)

// 端点角色。
const (
	RoleClient = "client"
	RoleServer = "server"
)

// 消息方向。
const (
	DirectionClientToServer = "c2s"
	DirectionServerToClient = "s2c"
)

// Protocol 描述一个开放协议，容纳多个演进版本。
type Protocol struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Owner       string    `json:"owner"`
	CreatedAt   time.Time `json:"created_at"`
}

// ProtocolVersion 是协议的一个具体版本，具备独立状态机。
type ProtocolVersion struct {
	ID          int64     `json:"id"`
	ProtocolID  int64     `json:"protocol_id"`
	Major       int       `json:"major"`
	Minor       int       `json:"minor"`
	Patch       int       `json:"patch"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	ValidatedAt *time.Time `json:"validated_at,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	RetiredAt   *time.Time `json:"retired_at,omitempty"`
}

// VersionKey 返回 major.minor.patch 字符串。
func (v ProtocolVersion) VersionKey() string {
	return formatVersion(v.Major, v.Minor, v.Patch)
}

// Message 属于某个协议版本，携带一组字段。
type Message struct {
	ID          int64     `json:"id"`
	VersionID   int64     `json:"version_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Field 是消息中的一个字段，携带语义与默认值。
type Field struct {
	ID             int64     `json:"id"`
	MessageID      int64     `json:"message_id"`
	Number         int       `json:"number"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Semantics      string    `json:"semantics"`
	HasDefault     bool      `json:"has_default"`
	DefaultValue   string    `json:"default_value,omitempty"`
	ChangeCount    int       `json:"change_count"`
	LastChangedBy  string    `json:"last_changed_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Capability 是协议版本声明的能力开关。
type Capability struct {
	ID           int64     `json:"id"`
	VersionID    int64     `json:"version_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	ExclusiveKey string    `json:"exclusive_key,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// EndpointDecl 是端点（客户端或服务端）的版本与能力声明。
type EndpointDecl struct {
	ID              int64     `json:"id"`
	ProtocolID      int64     `json:"protocol_id"`
	Name            string    `json:"name"`
	Role            string    `json:"role"`
	MinMajor        int       `json:"min_major"`
	MinMinor        int       `json:"min_minor"`
	MaxMajor        int       `json:"max_major"`
	MaxMinor        int       `json:"max_minor"`
	RejectUnknown   bool      `json:"reject_unknown"`
	Capabilities    []string  `json:"capabilities"`
	CreatedAt       time.Time `json:"created_at"`
}

// Proof 是一次端点兼容性证明的计算结果。
type Proof struct {
	ID               int64     `json:"id"`
	ProtocolID       int64     `json:"protocol_id"`
	ClientEndpointID int64     `json:"client_endpoint_id"`
	ServerEndpointID int64     `json:"server_endpoint_id"`
	Status           string    `json:"status"`
	Summary          string    `json:"summary"`
	CreatedAt        time.Time `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

// ProofStep 是证明中的单条证据：某消息某方向的字段约束结论。
type ProofStep struct {
	ID        int64     `json:"id"`
	ProofID   int64     `json:"proof_id"`
	Seq       int       `json:"seq"`
	Direction string    `json:"direction"`
	Message   string    `json:"message"`
	FieldRef  string    `json:"field_ref,omitempty"`
	Verdict   string    `json:"verdict"`
	Reason    string    `json:"reason"`
}

// Contract 是审查通过的兼容矩阵的冻结快照。
type Contract struct {
	ID             int64     `json:"id"`
	ProtocolID     int64     `json:"protocol_id"`
	Name           string    `json:"name"`
	Status         string    `json:"status"`
	MatrixHash     string    `json:"matrix_hash"`
	VersionHash    string    `json:"version_hash"`
	CapabilityHash string    `json:"capability_hash"`
	ProofID        int64     `json:"proof_id"`
	SupersededBy   *int64    `json:"superseded_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	FrozenAt       *time.Time `json:"frozen_at,omitempty"`
}

// ContractEntry 是契约冻结时的矩阵条目（方向 + 消息 + 结论）。
type ContractEntry struct {
	ID         int64  `json:"id"`
	ContractID int64  `json:"contract_id"`
	Direction  string `json:"direction"`
	Message    string `json:"message"`
	Verdict    string `json:"verdict"`
}

// DiffEntry 描述两个版本之间某个元素的差异。
type DiffEntry struct {
	Kind     string `json:"kind"`
	Element  string `json:"element"`
	Change   string `json:"change"`
	Detail   string `json:"detail"`
}

func formatVersion(major, minor, patch int) string {
	b := make([]byte, 0, 16)
	b = appendInt(b, major)
	b = append(b, '.')
	b = appendInt(b, minor)
	b = append(b, '.')
	b = appendInt(b, patch)
	return string(b)
}

func appendInt(b []byte, v int) []byte {
	if v == 0 {
		return append(b, '0')
	}
	if v < 0 {
		b = append(b, '-')
		v = -v
	}
	var tmp [12]byte
	i := len(tmp)
	for v > 0 {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
	}
	return append(b, tmp[i:]...)
}
