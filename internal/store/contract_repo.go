package store

import (
	"database/sql"
	"fmt"

	"task173-protoevolve/internal/model"
)

// ContractRepo 负责兼容契约与矩阵条目的持久化。
type ContractRepo struct {
	db *sql.DB
}

// CreateContract 创建契约（状态 draft），并写入矩阵条目。
func (r *ContractRepo) CreateContract(c *model.Contract, entries []model.ContractEntry) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO contracts(protocol_id,name,status,matrix_hash,version_hash,capability_hash,
		                      proof_id,superseded_by,created_at,frozen_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		c.ProtocolID, c.Name, model.ContractDraft, c.MatrixHash, c.VersionHash,
		c.CapabilityHash, c.ProofID, nil, nowText(), nil,
	)
	if err != nil {
		return fmt.Errorf("创建契约失败: %w", err)
	}
	id, _ := res.LastInsertId()
	c.ID = id
	c.Status = model.ContractDraft
	for _, e := range entries {
		if _, err := tx.Exec(
			`INSERT INTO contract_entries(contract_id,direction,message,verdict) VALUES(?,?,?,?)`,
			id, e.Direction, e.Message, e.Verdict,
		); err != nil {
			return fmt.Errorf("写入矩阵条目失败: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// GetContract 按 ID 查询契约。
func (r *ContractRepo) GetContract(id int64) (*model.Contract, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,name,status,matrix_hash,version_hash,capability_hash,
		        proof_id,superseded_by,created_at,frozen_at FROM contracts WHERE id=?`, id,
	)
	return scanContract(row)
}

// ListContracts 返回某协议的契约列表；protocolID<=0 时返回全部。
func (r *ContractRepo) ListContracts(protocolID int64) ([]model.Contract, error) {
	var rows *sql.Rows
	var err error
	if protocolID <= 0 {
		rows, err = r.db.Query(
			`SELECT id,protocol_id,name,status,matrix_hash,version_hash,capability_hash,
			        proof_id,superseded_by,created_at,frozen_at FROM contracts ORDER BY id DESC`)
	} else {
		rows, err = r.db.Query(
			`SELECT id,protocol_id,name,status,matrix_hash,version_hash,capability_hash,
			        proof_id,superseded_by,created_at,frozen_at FROM contracts WHERE protocol_id=? ORDER BY id DESC`, protocolID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Contract
	for rows.Next() {
		c, err := scanContract(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// FreezeContract 冻结契约（状态 -> frozen），不允许非 draft 状态被冻结。
func (r *ContractRepo) FreezeContract(id int64) (*model.Contract, error) {
	res, err := r.db.Exec(
		`UPDATE contracts SET status=?, frozen_at=? WHERE id=? AND status=?`,
		model.ContractFrozen, nowText(), id, model.ContractDraft,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, model.NewConflict("契约 %d 当前不可冻结（已冻结或已替代）", id)
	}
	return r.GetContract(id)
}

// SupersedeContract 将旧契约标记为已替代并记录替代者 ID。
func (r *ContractRepo) SupersedeContract(oldID, newID int64) error {
	res, err := r.db.Exec(
		`UPDATE contracts SET status=?, superseded_by=? WHERE id=? AND status IN (?,?)`,
		model.ContractSuperseded, newID, oldID, model.ContractDraft, model.ContractFrozen,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.NewConflict("契约 %d 已被替代，无法再次派生", oldID)
	}
	return nil
}

// ListContractEntries 返回契约的矩阵条目。
func (r *ContractRepo) ListContractEntries(contractID int64) ([]model.ContractEntry, error) {
	rows, err := r.db.Query(
		`SELECT id,contract_id,direction,message,verdict FROM contract_entries WHERE contract_id=? ORDER BY direction,message`, contractID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ContractEntry
	for rows.Next() {
		var e model.ContractEntry
		if err := rows.Scan(&e.ID, &e.ContractID, &e.Direction, &e.Message, &e.Verdict); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func scanContract(row interface{ Scan(...any) error }) (*model.Contract, error) {
	var c model.Contract
	var supersededBy sql.NullInt64
	var created string
	var frozen sql.NullString
	if err := row.Scan(&c.ID, &c.ProtocolID, &c.Name, &c.Status, &c.MatrixHash,
		&c.VersionHash, &c.CapabilityHash, &c.ProofID, &supersededBy, &created, &frozen); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("contract", 0)
		}
		return nil, err
	}
	if supersededBy.Valid {
		v := supersededBy.Int64
		c.SupersededBy = &v
	}
	if t := parseTime(created); t != nil {
		c.CreatedAt = *t
	}
	c.FrozenAt = parseTime(frozen.String)
	return &c, nil
}

var _ = fmt.Sprintf
