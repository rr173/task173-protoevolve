package model

import "fmt"

// ErrNotFound 表示资源不存在。
type ErrNotFound struct {
	Kind string
	ID   int64
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("%s(id=%d) 不存在", e.Kind, e.ID)
}

// ErrConflict 表示状态机或唯一约束冲突。
type ErrConflict struct {
	Reason string
}

func (e *ErrConflict) Error() string {
	return "操作冲突: " + e.Reason
}

// ErrInvalid 表示输入不合法。
type ErrInvalid struct {
	Reason string
}

func (e *ErrInvalid) Error() string {
	return "非法输入: " + e.Reason
}

// ErrState 表示状态机流转非法。
type ErrState struct {
	Entity string
	From   string
	To     string
}

func (e *ErrState) Error() string {
	return fmt.Sprintf("状态流转非法: %s 不能从 %s 变为 %s", e.Entity, e.From, e.To)
}

// NewNotFound 构造资源不存在错误。
func NewNotFound(kind string, id int64) *ErrNotFound {
	return &ErrNotFound{Kind: kind, ID: id}
}

// NewConflict 构造冲突错误。
func NewConflict(format string, args ...any) *ErrConflict {
	return &ErrConflict{Reason: fmt.Sprintf(format, args...)}
}

// NewInvalid 构造输入错误。
func NewInvalid(format string, args ...any) *ErrInvalid {
	return &ErrInvalid{Reason: fmt.Sprintf(format, args...)}
}

// NewState 构造状态机错误。
func NewState(entity, from, to string) *ErrState {
	return &ErrState{Entity: entity, From: from, To: to}
}

// IsNotFound 判断错误是否为资源不存在。
func IsNotFound(err error) bool {
	_, ok := err.(*ErrNotFound)
	return ok
}

// IsConflict 判断错误是否为冲突。
func IsConflict(err error) bool {
	_, ok := err.(*ErrConflict)
	return ok
}

// IsInvalid 判断错误是否为输入非法。
func IsInvalid(err error) bool {
	_, ok := err.(*ErrInvalid)
	return ok
}

// IsState 判断错误是否为状态机非法。
func IsState(err error) bool {
	_, ok := err.(*ErrState)
	return ok
}
