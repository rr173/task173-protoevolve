package store

import (
	"database/sql"
	"fmt"

	"task173-protoevolve/internal/model"
)

// ProofRepo 负责兼容证明与证明步骤的持久化。
type ProofRepo struct {
	db *sql.DB
}

// CreateProof 创建证明记录（状态 pending）。
func (r *ProofRepo) CreateProof(p *model.Proof) error {
	res, err := r.db.Exec(
		`INSERT INTO proofs(protocol_id,client_endpoint_id,server_endpoint_id,status,summary,created_at)
		 VALUES(?,?,?,?,?,?)`,
		p.ProtocolID, p.ClientEndpointID, p.ServerEndpointID, model.ProofPending, "", nowText(),
	)
	if err != nil {
		return fmt.Errorf("创建证明失败: %w", err)
	}
	id, _ := res.LastInsertId()
	p.ID = id
	p.Status = model.ProofPending
	return nil
}

// GetProof 按 ID 查询证明。
func (r *ProofRepo) GetProof(id int64) (*model.Proof, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,client_endpoint_id,server_endpoint_id,status,summary,created_at,completed_at
		 FROM proofs WHERE id=?`, id,
	)
	var p model.Proof
	var created string
	var completed sql.NullString
	if err := row.Scan(&p.ID, &p.ProtocolID, &p.ClientEndpointID, &p.ServerEndpointID,
		&p.Status, &p.Summary, &created, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("proof", id)
		}
		return nil, err
	}
	if t := parseTime(created); t != nil {
		p.CreatedAt = *t
	}
	p.CompletedAt = parseTime(completed.String)
	return &p, nil
}

// ListProofs 返回某协议的证明列表；protocolID<=0 时返回全部。
func (r *ProofRepo) ListProofs(protocolID int64) ([]model.Proof, error) {
	var rows *sql.Rows
	var err error
	if protocolID <= 0 {
		rows, err = r.db.Query(
			`SELECT id,protocol_id,client_endpoint_id,server_endpoint_id,status,summary,created_at,completed_at
			 FROM proofs ORDER BY id DESC`)
	} else {
		rows, err = r.db.Query(
			`SELECT id,protocol_id,client_endpoint_id,server_endpoint_id,status,summary,created_at,completed_at
			 FROM proofs WHERE protocol_id=? ORDER BY id DESC`, protocolID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Proof
	for rows.Next() {
		var p model.Proof
		var created string
	var completed sql.NullString
		if err := rows.Scan(&p.ID, &p.ProtocolID, &p.ClientEndpointID, &p.ServerEndpointID,
			&p.Status, &p.Summary, &created, &completed); err != nil {
			return nil, err
		}
		if t := parseTime(created); t != nil {
			p.CreatedAt = *t
		}
		p.CompletedAt = parseTime(completed.String)
		out = append(out, p)
	}
	return out, rows.Err()
}

// CompleteProof 以原子事务写入证明结论与全部步骤。
func (r *ProofRepo) CompleteProof(p *model.Proof, steps []model.ProofStep) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`UPDATE proofs SET status=?, summary=?, completed_at=? WHERE id=?`,
		p.Status, p.Summary, nowText(), p.ID,
	); err != nil {
		return fmt.Errorf("更新证明失败: %w", err)
	}
	for _, s := range steps {
		if _, err := tx.Exec(
			`INSERT INTO proof_steps(proof_id,seq,direction,message,field_ref,verdict,reason)
			 VALUES(?,?,?,?,?,?,?)`,
			p.ID, s.Seq, s.Direction, s.Message, s.FieldRef, s.Verdict, s.Reason,
		); err != nil {
			return fmt.Errorf("写入证明步骤失败: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	now := nowText()
	p.CompletedAt = parseTime(now)
	return nil
}

// ListProofSteps 返回证明的全部步骤。
func (r *ProofRepo) ListProofSteps(proofID int64) ([]model.ProofStep, error) {
	rows, err := r.db.Query(
		`SELECT id,proof_id,seq,direction,message,field_ref,verdict,reason
		 FROM proof_steps WHERE proof_id=? ORDER BY seq`, proofID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ProofStep
	for rows.Next() {
		var s model.ProofStep
		if err := rows.Scan(&s.ID, &s.ProofID, &s.Seq, &s.Direction, &s.Message,
			&s.FieldRef, &s.Verdict, &s.Reason); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// LastProofByEndpoints 查询两端点最近一次证明（用于幂等）。
func (r *ProofRepo) LastProofByEndpoints(clientID, serverID int64) (*model.Proof, error) {
	row := r.db.QueryRow(
		`SELECT id,protocol_id,client_endpoint_id,server_endpoint_id,status,summary,created_at,completed_at
		 FROM proofs WHERE client_endpoint_id=? AND server_endpoint_id=?
		 ORDER BY id DESC LIMIT 1`, clientID, serverID,
	)
	var p model.Proof
	var created string
	var completed sql.NullString
	if err := row.Scan(&p.ID, &p.ProtocolID, &p.ClientEndpointID, &p.ServerEndpointID,
		&p.Status, &p.Summary, &created, &completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound("proof", 0)
		}
		return nil, err
	}
	if t := parseTime(created); t != nil {
		p.CreatedAt = *t
	}
	p.CompletedAt = parseTime(completed.String)
	return &p, nil
}

var _ = fmt.Sprintf
