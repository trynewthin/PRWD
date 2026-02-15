package core

import (
	"fmt"
	"time"

	"github.com/trynewthin/prwd/internal/db"
)

// PhaseService 管理阶段
type PhaseService struct {
	db *db.DB
}

func NewPhaseService(d *db.DB) *PhaseService {
	return &PhaseService{db: d}
}

// Phase 表示一个阶段
type Phase struct {
	ID          int
	Sprint      int
	Seq         int
	Title       string
	Status      string
	StartedAt   *string
	CompletedAt *string
	CreatedAt   string
}

// Add 添加一个新阶段
func (s *PhaseService) Add(title string) (*Phase, error) {
	plan := NewPlanService(s.db)
	p, err := plan.Get()
	if err != nil {
		return nil, err
	}

	// 获取当前最大 seq
	var maxSeq int
	s.db.QueryRow(
		"SELECT COALESCE(MAX(seq), 0) FROM phase WHERE sprint = ?", p.CurrentSprint,
	).Scan(&maxSeq)

	result, err := s.db.Exec(
		"INSERT INTO phase (sprint, seq, title) VALUES (?, ?, ?)",
		p.CurrentSprint, maxSeq+1, title,
	)
	if err != nil {
		return nil, fmt.Errorf("添加阶段失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return &Phase{
		ID:     int(id),
		Sprint: p.CurrentSprint,
		Seq:    maxSeq + 1,
		Title:  title,
		Status: "pending",
	}, nil
}

// UpdateStatus 更新阶段状态
func (s *PhaseService) UpdateStatus(seq int, status string) error {
	if status != "pending" && status != "active" && status != "done" {
		return fmt.Errorf("无效状态: %s（可选: pending, active, done）", status)
	}

	plan := NewPlanService(s.db)
	p, err := plan.Get()
	if err != nil {
		return err
	}

	// 检查阶段是否存在
	var id int
	err = s.db.QueryRow(
		"SELECT id FROM phase WHERE sprint = ? AND seq = ?", p.CurrentSprint, seq,
	).Scan(&id)
	if err != nil {
		return fmt.Errorf("阶段 %d 不存在", seq)
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	switch status {
	case "active":
		_, err = s.db.Exec(
			"UPDATE phase SET status = 'active', started_at = ? WHERE id = ?", now, id,
		)
	case "done":
		_, err = s.db.Exec(
			"UPDATE phase SET status = 'done', completed_at = ? WHERE id = ?", now, id,
		)
		// 自动激活下一个阶段
		if err == nil {
			s.db.Exec(
				`UPDATE phase SET status = 'active', started_at = ?
				 WHERE sprint = ? AND seq = ? AND status = 'pending'`,
				now, p.CurrentSprint, seq+1,
			)
		}
	case "pending":
		_, err = s.db.Exec(
			"UPDATE phase SET status = 'pending', started_at = NULL, completed_at = NULL WHERE id = ?", id,
		)
	}

	if err != nil {
		return fmt.Errorf("更新阶段状态失败: %w", err)
	}
	return nil
}

// List 列出当前 Sprint 的所有阶段
func (s *PhaseService) List() ([]Phase, error) {
	plan := NewPlanService(s.db)
	p, err := plan.Get()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		"SELECT id, sprint, seq, title, status, started_at, completed_at, created_at FROM phase WHERE sprint = ? ORDER BY seq",
		p.CurrentSprint,
	)
	if err != nil {
		return nil, fmt.Errorf("查询阶段失败: %w", err)
	}
	defer rows.Close()

	var phases []Phase
	for rows.Next() {
		var ph Phase
		if err := rows.Scan(&ph.ID, &ph.Sprint, &ph.Seq, &ph.Title, &ph.Status, &ph.StartedAt, &ph.CompletedAt, &ph.CreatedAt); err != nil {
			return nil, err
		}
		phases = append(phases, ph)
	}
	return phases, nil
}

// Current 获取当前活跃阶段
func (s *PhaseService) Current() (*Phase, error) {
	plan := NewPlanService(s.db)
	p, err := plan.Get()
	if err != nil {
		return nil, err
	}

	ph := &Phase{}
	err = s.db.QueryRow(
		"SELECT id, sprint, seq, title, status, started_at, completed_at, created_at FROM phase WHERE sprint = ? AND status = 'active' LIMIT 1",
		p.CurrentSprint,
	).Scan(&ph.ID, &ph.Sprint, &ph.Seq, &ph.Title, &ph.Status, &ph.StartedAt, &ph.CompletedAt, &ph.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("无活跃阶段")
	}
	return ph, nil
}
