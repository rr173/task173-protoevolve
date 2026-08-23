// Package store 提供基于 SQLite 的持久化存储与重启恢复。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const timeFormat = time.RFC3339Nano

// Store 持有数据库连接并聚合各仓储。
type Store struct {
	db *sql.DB
}

// NewProtocolRepo 构造协议仓储。
func NewProtocolRepo(db *sql.DB) *ProtocolRepo { return &ProtocolRepo{db: db} }

// NewMessageRepo 构造消息仓储。
func NewMessageRepo(db *sql.DB) *MessageRepo { return &MessageRepo{db: db} }

// NewCapabilityRepo 构造能力仓储。
func NewCapabilityRepo(db *sql.DB) *CapabilityRepo { return &CapabilityRepo{db: db} }

// NewProofRepo 构造证明仓储。
func NewProofRepo(db *sql.DB) *ProofRepo { return &ProofRepo{db: db} }

// NewContractRepo 构造契约仓储。
func NewContractRepo(db *sql.DB) *ContractRepo { return &ContractRepo{db: db} }

// Open 打开（或创建）指定路径的 SQLite 数据库并执行迁移。
func Open(path string) (*Store, error) {
	if path == "" {
		path = "protoevolve.db"
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭数据库。
func (s *Store) Close() error {
	return s.db.Close()
}

// DB 暴露底层连接（仅供事务使用）。
func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate() error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS protocols (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			owner TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS protocol_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			protocol_id INTEGER NOT NULL REFERENCES protocols(id),
			major INTEGER NOT NULL,
			minor INTEGER NOT NULL,
			patch INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'draft',
			created_at TEXT NOT NULL,
			validated_at TEXT,
			published_at TEXT,
			retired_at TEXT,
			UNIQUE(protocol_id, major, minor, patch)
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL REFERENCES protocol_versions(id),
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(version_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS fields (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			message_id INTEGER NOT NULL REFERENCES messages(id),
			number INTEGER NOT NULL,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			semantics TEXT NOT NULL DEFAULT 'added',
			has_default INTEGER NOT NULL DEFAULT 0,
			default_value TEXT NOT NULL DEFAULT '',
			change_count INTEGER NOT NULL DEFAULT 0,
			last_changed_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(message_id, number)
		)`,
		`CREATE TABLE IF NOT EXISTS capabilities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL REFERENCES protocol_versions(id),
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			exclusive_key TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'declared',
			created_at TEXT NOT NULL,
			UNIQUE(version_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS endpoints (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			protocol_id INTEGER NOT NULL REFERENCES protocols(id),
			name TEXT NOT NULL,
			role TEXT NOT NULL,
			min_major INTEGER NOT NULL,
			min_minor INTEGER NOT NULL,
			max_major INTEGER NOT NULL,
			max_minor INTEGER NOT NULL,
			reject_unknown INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			UNIQUE(protocol_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS endpoint_capabilities (
			endpoint_id INTEGER NOT NULL REFERENCES endpoints(id),
			capability TEXT NOT NULL,
			PRIMARY KEY(endpoint_id, capability)
		)`,
		`CREATE TABLE IF NOT EXISTS proofs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			protocol_id INTEGER NOT NULL,
			client_endpoint_id INTEGER NOT NULL,
			server_endpoint_id INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			summary TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			completed_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS proof_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			proof_id INTEGER NOT NULL REFERENCES proofs(id),
			seq INTEGER NOT NULL,
			direction TEXT NOT NULL,
			message TEXT NOT NULL,
			field_ref TEXT NOT NULL DEFAULT '',
			verdict TEXT NOT NULL,
			reason TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS contracts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			protocol_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			matrix_hash TEXT NOT NULL DEFAULT '',
			version_hash TEXT NOT NULL DEFAULT '',
			capability_hash TEXT NOT NULL DEFAULT '',
			proof_id INTEGER NOT NULL,
			superseded_by INTEGER,
			created_at TEXT NOT NULL,
			frozen_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS contract_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			contract_id INTEGER NOT NULL REFERENCES contracts(id),
			direction TEXT NOT NULL,
			message TEXT NOT NULL,
			verdict TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_versions_protocol ON protocol_versions(protocol_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_version ON messages(version_id)`,
		`CREATE INDEX IF NOT EXISTS idx_fields_message ON fields(message_id)`,
		`CREATE INDEX IF NOT EXISTS idx_caps_version ON capabilities(version_id)`,
		`CREATE INDEX IF NOT EXISTS idx_proofs_protocol ON proofs(protocol_id)`,
		`CREATE INDEX IF NOT EXISTS idx_steps_proof ON proof_steps(proof_id)`,
		`CREATE INDEX IF NOT EXISTS idx_contracts_protocol ON contracts(protocol_id)`,
		`CREATE INDEX IF NOT EXISTS idx_entries_contract ON contract_entries(contract_id)`,
	}
	for _, q := range schema {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("迁移失败 (%s): %w", firstWord(q), err)
		}
	}
	return nil
}

func firstWord(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '(' {
			return s[:i]
		}
	}
	return s
}

func nowText() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func parseTime(s string) *time.Time {
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return &t
	}
	return nil
}
