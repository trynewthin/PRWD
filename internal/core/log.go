package core

import (
	"fmt"

	"github.com/trynewthin/prwd/internal/db"
)

// LogService 管理日志（发现/笔记/决策）
type LogService struct {
	db *db.DB
}

func NewLogService(d *db.DB) *LogService {
	return &LogService{db: d}
}

// LogEntry 表示一条日志
type LogEntry struct {
	ID        int
	Sprint    int
	PhaseID   *int
	Type      string
	Content   string
	Reason    *string
	CreatedAt string
}

// Add 添加一条日志
func (s *LogService) Add(logType, content, reason string) (*LogEntry, error) {
	if logType != "finding" && logType != "note" && logType != "decision" {
		return nil, fmt.Errorf("无效类型: %s（可选: finding, note, decision）", logType)
	}
	if logType == "decision" && reason == "" {
		return nil, fmt.Errorf("决策必须附带理由（--reason）")
	}

	plan := NewPlanService(s.db)
	p, err := plan.Get()
	if err != nil {
		return nil, err
	}

	// 获取当前活跃阶段 ID
	var phaseID *int
	var pid int
	if err := s.db.QueryRow(
		"SELECT id FROM phase WHERE sprint = ? AND status = 'active' LIMIT 1", p.CurrentSprint,
	).Scan(&pid); err == nil {
		phaseID = &pid
	}

	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}

	result, err := s.db.Exec(
		"INSERT INTO log (sprint, phase_id, type, content, reason) VALUES (?, ?, ?, ?, ?)",
		p.CurrentSprint, phaseID, logType, content, reasonPtr,
	)
	if err != nil {
		return nil, fmt.Errorf("添加日志失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return &LogEntry{
		ID:      int(id),
		Sprint:  p.CurrentSprint,
		PhaseID: phaseID,
		Type:    logType,
		Content: content,
		Reason:  reasonPtr,
	}, nil
}

// Recent 获取最近的日志
func (s *LogService) Recent(limit int, logType string) ([]LogEntry, error) {
	query := "SELECT id, sprint, phase_id, type, content, reason, created_at FROM log"
	var args []any

	if logType != "" {
		query += " WHERE type = ?"
		args = append(args, logType)
	}
	query += " ORDER BY created_at DESC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询日志失败: %w", err)
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		if err := rows.Scan(&e.ID, &e.Sprint, &e.PhaseID, &e.Type, &e.Content, &e.Reason, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}
