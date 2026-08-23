package store

import (
	"database/sql"
	"fmt"

	"task173-protoevolve/internal/model"
)

// CapabilityRepo 负责能力声明与端点声明的持久化。
type CapabilityRepo struct {
	db *sql.DB
}

// CreateCapability 声明一个能力；同一版本能力名唯一。
func (r *CapabilityRepo) CreateCapability(c *model.Capability) error {
	res, err := r.db.Exec(
		`INSERT INTO capabilities(version_id,name,description,exclusive_key,status,created_at)
		 VALUES(?,?,?,?,?,?)`,
		c.VersionID, c.Name, c.Description, c.ExclusiveKey, model.CapDeclared, nowText(),
	)
	if err != nil {
		return fmt.Errorf("声明能力失败: %w", err)
	}
	id, _ := res.LastInsertId()
	c.ID = id
	c.Status = model.CapDeclared
	return nil
}

// ListCapabilities 返回某版本的能力列表。
func (r *CapabilityRepo) ListCapabilities(versionID int64) ([]model.Capability, error) {
	rows, err := r.db.Query(`SELECT id,version_id,name,description,exclusive_key,status,created_at FROM capabilities WHERE version_id=? ORDER BY name`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Capability
	for rows.Next() {
		var c model.Capability
		var created string
		if err := rows.Scan(&c.ID, &c.VersionID, &c.Name, &c.Description, &c.ExclusiveKey, &c.Status, &created); err != nil {
			return nil, err
		}
		if t := parseTime(created); t != nil {
			c.CreatedAt = *t
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListVersionCapabilityNames 返回版本的能力名列表（去重）。
func (r *CapabilityRepo) ListVersionCapabilityNames(versionID int64) ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT name FROM capabilities WHERE version_id=? ORDER BY name`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// CreateEndpoint 登记端点声明；同一协议下端点名唯一。
func (r *CapabilityRepo) CreateEndpoint(e *model.EndpointDecl) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO endpoints(protocol_id,name,role,min_major,min_minor,max_major,max_minor,reject_unknown,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		e.ProtocolID, e.Name, e.Role, e.MinMajor, e.MinMinor, e.MaxMajor, e.MaxMinor,
		boolInt(e.RejectUnknown), nowText(),
	)
	if err != nil {
		return fmt.Errorf("登记端点失败: %w", err)
	}
	id, _ := res.LastInsertId()
	e.ID = id
	for _, capName := range e.Capabilities {
		if _, err := tx.Exec(
			`INSERT INTO endpoint_capabilities(endpoint_id,capability) VALUES(?,?)`, id, capName,
		); err != nil {
			return fmt.Errorf("登记端点能力失败: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// GetEndpoint 按 ID 查询端点（含能力列表）。
func (r *CapabilityRepo) GetEndpoint(id int64) (*model.EndpointDecl, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,name,role,min_major,min_minor,max_major,max_minor,reject_unknown,created_at
		 FROM endpoints WHERE id=?`, id,
	)
	var e model.EndpointDecl
	var reject int
	var created string
	if err := row.Scan(&e.ID, &e.ProtocolID, &e.Name, &e.Role, &e.MinMajor, &e.MinMinor,
		&e.MaxMajor, &e.MaxMinor, &reject, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("endpoint", id)
		}
		return nil, err
	}
	e.RejectUnknown = reject == 1
	if t := parseTime(created); t != nil {
		e.CreatedAt = *t
	}
	caps, err := r.endpointCapabilities(id)
	if err != nil {
		return nil, err
	}
	e.Capabilities = caps
	return &e, nil
}

// ListEndpoints 返回某协议的全部端点。
func (r *CapabilityRepo) ListEndpoints(protocolID int64) ([]model.EndpointDecl, error) {
	rows, err := r.db.Query(
		`SELECT id,protocol_id,name,role,min_major,min_minor,max_major,max_minor,reject_unknown,created_at
		 FROM endpoints WHERE protocol_id=? ORDER BY id`, protocolID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EndpointDecl
	for rows.Next() {
		var e model.EndpointDecl
		var reject int
		var created string
		if err := rows.Scan(&e.ID, &e.ProtocolID, &e.Name, &e.Role, &e.MinMajor, &e.MinMinor,
			&e.MaxMajor, &e.MaxMinor, &reject, &created); err != nil {
			return nil, err
		}
		e.RejectUnknown = reject == 1
		if t := parseTime(created); t != nil {
			e.CreatedAt = *t
		}
		caps, err := r.endpointCapabilities(e.ID)
		if err != nil {
			return nil, err
		}
		e.Capabilities = caps
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *CapabilityRepo) endpointCapabilities(endpointID int64) ([]string, error) {
	rows, err := r.db.Query(`SELECT capability FROM endpoint_capabilities WHERE endpoint_id=? ORDER BY capability`, endpointID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
