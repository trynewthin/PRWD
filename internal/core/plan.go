package core

import (
	"fmt"
	"time"

	"github.com/trynewthin/prwd/internal/db"
)

// PlanService 管理计划生命周期
type PlanService struct {
	db *db.DB
}

func NewPlanService(d *db.DB) *PlanService {
	return &PlanService{db: d}
}

// Plan 表示一个计划
type Plan struct {
	ID            int
	Goal          string
	CurrentSprint int
	CreatedAt     string
	UpdatedAt     string
}

// Init 初始化一个新计划
func (s *PlanService) Init(goal string, phases []string) error {
	// 检查是否已有计划
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM plan").Scan(&count); err != nil {
		return fmt.Errorf("检查计划失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("计划已存在，如需重新初始化请先删除 .agent/prwd.db")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 创建计划
	if _, err := tx.Exec(
		"INSERT INTO plan (id, goal) VALUES (1, ?)", goal,
	); err != nil {
		return fmt.Errorf("创建计划失败: %w", err)
	}

	// 创建阶段
	for i, title := range phases {
		status := "pending"
		if i == 0 {
			status = "active"
		}
		var startedAt *string
		if i == 0 {
			now := time.Now().Format("2006-01-02 15:04:05")
			startedAt = &now
		}
		if _, err := tx.Exec(
			"INSERT INTO phase (sprint, seq, title, status, started_at) VALUES (1, ?, ?, ?, ?)",
			i+1, title, status, startedAt,
		); err != nil {
			return fmt.Errorf("创建阶段失败: %w", err)
		}
	}

	return tx.Commit()
}

// Get 获取当前计划
func (s *PlanService) Get() (*Plan, error) {
	p := &Plan{}
	err := s.db.QueryRow(
		"SELECT id, goal, current_sprint, created_at, updated_at FROM plan WHERE id = 1",
	).Scan(&p.ID, &p.Goal, &p.CurrentSprint, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("获取计划失败（请先运行 prwd init）: %w", err)
	}
	return p, nil
}

// Brief 生成精简摘要
type BriefInfo struct {
	Goal           string
	CurrentPhase   string
	PhaseProgress  string
	ActiveErrors   int
	TotalErrors    int
	ResolvedErrors int
	FindingCount   int
	DecisionCount  int
	LastDecision   string
	Contexts       []ContextItem
}

func (s *PlanService) Brief() (*BriefInfo, error) {
	plan, err := s.Get()
	if err != nil {
		return nil, err
	}

	info := &BriefInfo{Goal: plan.Goal}

	// 当前阶段
	var currentTitle string
	var currentSeq, totalPhases int
	err = s.db.QueryRow(
		"SELECT seq, title FROM phase WHERE sprint = ? AND status = 'active' LIMIT 1",
		plan.CurrentSprint,
	).Scan(&currentSeq, &currentTitle)
	if err != nil {
		currentTitle = "(无活跃阶段)"
		currentSeq = 0
	}
	s.db.QueryRow(
		"SELECT COUNT(*) FROM phase WHERE sprint = ?", plan.CurrentSprint,
	).Scan(&totalPhases)

	info.CurrentPhase = currentTitle
	info.PhaseProgress = fmt.Sprintf("Phase %d/%d", currentSeq, totalPhases)

	// 错误统计
	s.db.QueryRow("SELECT COUNT(*) FROM error WHERE status = 'active'").Scan(&info.ActiveErrors)
	s.db.QueryRow("SELECT COUNT(*) FROM error").Scan(&info.TotalErrors)
	s.db.QueryRow("SELECT COUNT(*) FROM error WHERE status = 'resolved'").Scan(&info.ResolvedErrors)

	// 记录统计
	s.db.QueryRow("SELECT COUNT(*) FROM log WHERE type = 'finding'").Scan(&info.FindingCount)
	s.db.QueryRow("SELECT COUNT(*) FROM log WHERE type = 'decision'").Scan(&info.DecisionCount)

	// 最近决策
	s.db.QueryRow(
		"SELECT content FROM log WHERE type = 'decision' ORDER BY created_at DESC LIMIT 1",
	).Scan(&info.LastDecision)

	// 上下文
	rows, err := s.db.Query(
		"SELECT category, key, value, priority FROM context ORDER BY priority DESC, category, key",
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var c ContextItem
			if err := rows.Scan(&c.Category, &c.Key, &c.Value, &c.Priority); err == nil {
				info.Contexts = append(info.Contexts, c)
			}
		}
	}

	return info, nil
}
