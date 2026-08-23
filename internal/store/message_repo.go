package store

import (
	"database/sql"
	"fmt"

	"task173-protoevolve/internal/model"
)

// MessageRepo 负责消息与字段的持久化。
type MessageRepo struct {
	db *sql.DB
}

// CreateMessage 在版本下创建消息，同一版本消息名唯一。
func (r *MessageRepo) CreateMessage(m *model.Message) error {
	res, err := r.db.Exec(
		`INSERT INTO messages(version_id,name,description,created_at) VALUES(?,?,?,?)`,
		m.VersionID, m.Name, m.Description, nowText(),
	)
	if err != nil {
		return fmt.Errorf("创建消息失败: %w", err)
	}
	id, _ := res.LastInsertId()
	m.ID = id
	return nil
}

// GetMessage 按 ID 查询消息。
func (r *MessageRepo) GetMessage(id int64) (*model.Message, error) {
	row := r.db.QueryRow(`SELECT id,version_id,name,description,created_at FROM messages WHERE id=?`, id)
	var m model.Message
	var created string
	if err := row.Scan(&m.ID, &m.VersionID, &m.Name, &m.Description, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("message", id)
		}
		return nil, err
	}
	if t := parseTime(created); t != nil {
		m.CreatedAt = *t
	}
	return &m, nil
}

// ListMessages 返回某版本的消息列表。
func (r *MessageRepo) ListMessages(versionID int64) ([]model.Message, error) {
	rows, err := r.db.Query(`SELECT id,version_id,name,description,created_at FROM messages WHERE version_id=? ORDER BY name`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Message
	for rows.Next() {
		var m model.Message
		var created string
		if err := rows.Scan(&m.ID, &m.VersionID, &m.Name, &m.Description, &created); err != nil {
			return nil, err
		}
		if t := parseTime(created); t != nil {
			m.CreatedAt = *t
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddField 添加字段；同一消息字段号唯一。
func (r *MessageRepo) AddField(f *model.Field) error {
	res, err := r.db.Exec(
		`INSERT INTO fields(message_id,number,name,type,semantics,has_default,default_value,
		                  change_count,last_changed_by,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,0,?,?,?)`,
		f.MessageID, f.Number, f.Name, f.Type, f.Semantics, boolInt(f.HasDefault),
		f.DefaultValue, f.LastChangedBy, nowText(), nowText(),
	)
	if err != nil {
		return fmt.Errorf("添加字段失败: %w", err)
	}
	id, _ := res.LastInsertId()
	f.ID = id
	return nil
}

// GetField 按 ID 查询字段。
func (r *MessageRepo) GetField(id int64) (*model.Field, error) {
	row := r.db.QueryRow(
		`SELECT id,message_id,number,name,type,semantics,has_default,default_value,
		        change_count,last_changed_by,created_at,updated_at FROM fields WHERE id=?`, id,
	)
	return scanField(row)
}

// ListFields 返回某消息的字段列表（按字段号排序）。
func (r *MessageRepo) ListFields(messageID int64) ([]model.Field, error) {
	rows, err := r.db.Query(
		`SELECT id,message_id,number,name,type,semantics,has_default,default_value,
		        change_count,last_changed_by,created_at,updated_at FROM fields WHERE message_id=? ORDER BY number`, messageID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Field
	for rows.Next() {
		f, err := scanField(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

// UpdateFieldSemantics 更新字段语义，并递增变更计数（用于并发冲突检测）。
func (r *MessageRepo) UpdateFieldSemantics(f *model.Field) error {
	res, err := r.db.Exec(
		`UPDATE fields SET semantics=?, has_default=?, default_value=?, change_count=change_count+1,
		                  last_changed_by=?, updated_at=? WHERE id=? AND change_count=?`,
		f.Semantics, boolInt(f.HasDefault), f.DefaultValue, f.LastChangedBy, nowText(), f.ID, f.ChangeCount,
	)
	if err != nil {
		return fmt.Errorf("更新字段语义失败: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.NewConflict("字段 %d 已被其他维护者修改，请基于最新版本重试", f.ID)
	}
	f.ChangeCount++
	return nil
}

// BatchListFields 按消息 ID 批量拉取字段，供证明引擎使用。
func (r *MessageRepo) BatchListFields(messageIDs []int64) (map[int64][]model.Field, error) {
	out := make(map[int64][]model.Field)
	for _, mid := range messageIDs {
		fields, err := r.ListFields(mid)
		if err != nil {
			return nil, err
		}
		out[mid] = fields
	}
	return out, nil
}

func scanField(row interface{ Scan(...any) error }) (*model.Field, error) {
	var f model.Field
	var hasDefault, changeCount int
	var created, updated string
	if err := row.Scan(&f.ID, &f.MessageID, &f.Number, &f.Name, &f.Type, &f.Semantics,
		&hasDefault, &f.DefaultValue, &changeCount, &f.LastChangedBy, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("field", 0)
		}
		return nil, err
	}
	f.HasDefault = hasDefault == 1
	f.ChangeCount = changeCount
	if t := parseTime(created); t != nil {
		f.CreatedAt = *t
	}
	if t := parseTime(updated); t != nil {
		f.UpdatedAt = *t
	}
	return &f, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
