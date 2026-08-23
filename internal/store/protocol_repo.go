package store

import (
	"database/sql"
	"fmt"
	"time"

	"task173-protoevolve/internal/model"
)

// ProtocolRepo 负责协议与协议版本的持久化。
type ProtocolRepo struct {
	db *sql.DB
}

// CreateProtocol 创建协议，名称唯一。
func (r *ProtocolRepo) CreateProtocol(p *model.Protocol) error {
	res, err := r.db.Exec(
		`INSERT INTO protocols(name, description, owner, created_at) VALUES(?,?,?,?)`,
		p.Name, p.Description, p.Owner, nowText(),
	)
	if err != nil {
		return fmt.Errorf("创建协议失败: %w", err)
	}
	id, _ := res.LastInsertId()
	p.ID = id
	return nil
}

// GetProtocol 按 ID 查询协议。
func (r *ProtocolRepo) GetProtocol(id int64) (*model.Protocol, error) {
	row := r.db.QueryRow(`SELECT id,name,description,owner,created_at FROM protocols WHERE id=?`, id)
	var p model.Protocol
	var created string
	if err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Owner, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("protocol", id)
		}
		return nil, err
	}
	if t := parseTime(created); t != nil {
		p.CreatedAt = *t
	}
	return &p, nil
}

// ListProtocols 返回全部协议。
func (r *ProtocolRepo) ListProtocols() ([]model.Protocol, error) {
	rows, err := r.db.Query(`SELECT id,name,description,owner,created_at FROM protocols ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Protocol
	for rows.Next() {
		var p model.Protocol
		var created string
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Owner, &created); err != nil {
			return nil, err
		}
		if t := parseTime(created); t != nil {
			p.CreatedAt = *t
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CreateVersion 为协议创建新版本，同一协议不允许重复的 major.minor.patch。
func (r *ProtocolRepo) CreateVersion(v *model.ProtocolVersion) error {
	res, err := r.db.Exec(
		`INSERT INTO protocol_versions(protocol_id,major,minor,patch,status,created_at)
		 VALUES(?,?,?,?,?,?)`,
		v.ProtocolID, v.Major, v.Minor, v.Patch, model.VersionDraft, nowText(),
	)
	if err != nil {
		return fmt.Errorf("创建协议版本失败: %w", err)
	}
	id, _ := res.LastInsertId()
	v.ID = id
	v.Status = model.VersionDraft
	return nil
}

// GetVersion 按 ID 查询版本。
func (r *ProtocolRepo) GetVersion(id int64) (*model.ProtocolVersion, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,major,minor,patch,status,created_at,validated_at,published_at,retired_at
		 FROM protocol_versions WHERE id=?`, id,
	)
	return scanVersion(row)
}

// ListVersions 返回某协议的全部版本。
func (r *ProtocolRepo) ListVersions(protocolID int64) ([]model.ProtocolVersion, error) {
	rows, err := r.db.Query(
		`SELECT id,protocol_id,major,minor,patch,status,created_at,validated_at,published_at,retired_at
		 FROM protocol_versions WHERE protocol_id=? ORDER BY major DESC, minor DESC, patch DESC`, protocolID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ProtocolVersion
	for rows.Next() {
		v, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

// UpdateVersionStatus 更新版本状态与对应时间戳。
func (r *ProtocolRepo) UpdateVersionStatus(v *model.ProtocolVersion) error {
	_, err := r.db.Exec(
		`UPDATE protocol_versions SET status=?, validated_at=?, published_at=?, retired_at=? WHERE id=?`,
		v.Status, tsOrNil(v.ValidatedAt), tsOrNil(v.PublishedAt), tsOrNil(v.RetiredAt), v.ID,
	)
	if err != nil {
		return fmt.Errorf("更新版本状态失败: %w", err)
	}
	return nil
}

// ResolveVersion 在协议中按版本区间解析实际使用的版本（取区间内最高可用非退休版本）。
func (r *ProtocolRepo) ResolveVersion(protocolID int64, minMajor, minMinor, maxMajor, maxMinor int) (*model.ProtocolVersion, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,major,minor,patch,status,created_at,validated_at,published_at,retired_at
		 FROM protocol_versions
		 WHERE protocol_id=?
		   AND status != ?
		   AND (major > ? OR (major = ? AND minor >= ?))
		   AND (major < ? OR (major = ? AND minor <= ?))
		 ORDER BY major DESC, minor DESC, patch DESC LIMIT 1`,
		protocolID, model.VersionRetired, minMajor, minMajor, minMinor, maxMajor, maxMajor, maxMinor,
	)
	return scanVersion(row)
}

func scanVersion(row interface{ Scan(...any) error }) (*model.ProtocolVersion, error) {
	var v model.ProtocolVersion
	var created string
	var validated, published, retired sql.NullString
	if err := row.Scan(&v.ID, &v.ProtocolID, &v.Major, &v.Minor, &v.Patch, &v.Status,
		&created, &validated, &published, &retired); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("protocol_version", 0)
		}
		return nil, err
	}
	if t := parseTime(created); t != nil {
		v.CreatedAt = *t
	}
	v.ValidatedAt = parseTime(validated.String)
	v.PublishedAt = parseTime(published.String)
	v.RetiredAt = parseTime(retired.String)
	return &v, nil
}

func tsOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(timeFormat)
}
