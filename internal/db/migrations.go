package db

import "fmt"

// migrate 执行数据库迁移
func (d *DB) migrate() error {
	var version int
	if err := d.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("读取 user_version 失败: %w", err)
	}

	migrations := []struct {
		version int
		sql     string
	}{
		{1, schemaV1},
	}

	for _, m := range migrations {
		if version < m.version {
			if _, err := d.Exec(m.sql); err != nil {
				return fmt.Errorf("迁移到 v%d 失败: %w", m.version, err)
			}
			if _, err := d.Exec(fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
				return fmt.Errorf("更新 user_version 失败: %w", err)
			}
		}
	}
	return nil
}

const schemaV1 = `
-- ═══ 项目上下文（静态，很少变） ═══
CREATE TABLE IF NOT EXISTS context (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    category  TEXT NOT NULL,
    key       TEXT NOT NULL,
    value     TEXT NOT NULL,
    priority  TEXT NOT NULL DEFAULT 'normal',
    created_at DATETIME DEFAULT (datetime('now', 'localtime')),
    updated_at DATETIME DEFAULT (datetime('now', 'localtime')),
    UNIQUE(category, key)
);

-- ═══ 计划 ═══
CREATE TABLE IF NOT EXISTS plan (
    id             INTEGER PRIMARY KEY,
    goal           TEXT NOT NULL,
    current_sprint INTEGER NOT NULL DEFAULT 1,
    created_at     DATETIME DEFAULT (datetime('now', 'localtime')),
    updated_at     DATETIME DEFAULT (datetime('now', 'localtime'))
);

-- ═══ 阶段 ═══
CREATE TABLE IF NOT EXISTS phase (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    sprint       INTEGER NOT NULL DEFAULT 1,
    seq          INTEGER NOT NULL,
    title        TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
    started_at   DATETIME,
    completed_at DATETIME,
    created_at   DATETIME DEFAULT (datetime('now', 'localtime'))
);

-- ═══ 记录（发现/笔记/决策统一表） ═══
CREATE TABLE IF NOT EXISTS log (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    sprint     INTEGER NOT NULL DEFAULT 1,
    phase_id   INTEGER REFERENCES phase(id),
    type       TEXT NOT NULL,
    content    TEXT NOT NULL,
    reason     TEXT,
    created_at DATETIME DEFAULT (datetime('now', 'localtime'))
);

-- ═══ 错误（链式追踪） ═══
CREATE TABLE IF NOT EXISTS error (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    sprint        INTEGER NOT NULL DEFAULT 1,
    phase_id      INTEGER REFERENCES phase(id),
    fingerprint   TEXT,
    severity      TEXT NOT NULL DEFAULT 'medium',
    summary       TEXT NOT NULL,
    context       TEXT,
    root_cause    TEXT,
    status        TEXT NOT NULL DEFAULT 'active',
    linked_log_id INTEGER REFERENCES log(id),
    created_at    DATETIME DEFAULT (datetime('now', 'localtime')),
    resolved_at   DATETIME
);

-- ═══ 错误尝试链 ═══
CREATE TABLE IF NOT EXISTS error_attempt (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    error_id    INTEGER NOT NULL REFERENCES error(id),
    attempt_num INTEGER NOT NULL,
    action      TEXT NOT NULL,
    result      TEXT NOT NULL,
    reason      TEXT,
    created_at  DATETIME DEFAULT (datetime('now', 'localtime'))
);

-- ═══ Sprint 归档摘要 ═══
CREATE TABLE IF NOT EXISTS sprint_archive (
    sprint         INTEGER PRIMARY KEY,
    summary        TEXT,
    phase_count    INTEGER,
    error_count    INTEGER,
    finding_count  INTEGER,
    decision_count INTEGER,
    archived_at    DATETIME DEFAULT (datetime('now', 'localtime'))
);

-- ═══ 全文搜索索引 ═══
CREATE VIRTUAL TABLE IF NOT EXISTS log_fts USING fts5(
    content, type,
    content=log,
    content_rowid=id
);

CREATE VIRTUAL TABLE IF NOT EXISTS error_fts USING fts5(
    summary, root_cause, context,
    content=error,
    content_rowid=id
);

-- ═══ FTS 触发器（自动同步） ═══
CREATE TRIGGER IF NOT EXISTS log_ai AFTER INSERT ON log BEGIN
    INSERT INTO log_fts(rowid, content, type) VALUES (new.id, new.content, new.type);
END;

CREATE TRIGGER IF NOT EXISTS log_ad AFTER DELETE ON log BEGIN
    INSERT INTO log_fts(log_fts, rowid, content, type) VALUES('delete', old.id, old.content, old.type);
END;

CREATE TRIGGER IF NOT EXISTS error_ai AFTER INSERT ON error BEGIN
    INSERT INTO error_fts(rowid, summary, root_cause, context) VALUES (new.id, new.summary, new.root_cause, new.context);
END;

CREATE TRIGGER IF NOT EXISTS error_au AFTER UPDATE ON error BEGIN
    INSERT INTO error_fts(error_fts, rowid, summary, root_cause, context) VALUES('delete', old.id, old.summary, old.root_cause, old.context);
    INSERT INTO error_fts(rowid, summary, root_cause, context) VALUES (new.id, new.summary, new.root_cause, new.context);
END;

CREATE TRIGGER IF NOT EXISTS error_ad AFTER DELETE ON error BEGIN
    INSERT INTO error_fts(error_fts, rowid, summary, root_cause, context) VALUES('delete', old.id, old.summary, old.root_cause, old.context);
END;
`
