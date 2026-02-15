package core

import (
	"fmt"
	"time"

	"github.com/trynewthin/prwd/internal/db"
)

// ErrorService 管理错误追踪
type ErrorService struct {
	db *db.DB
}

func NewErrorService(d *db.DB) *ErrorService {
	return &ErrorService{db: d}
}

// Error 表示一个错误
type Error struct {
	ID          int
	Sprint      int
	PhaseID     *int
	Fingerprint *string
	Severity    string
	Summary     string
	Context     *string
	RootCause   *string
	Status      string
	CreatedAt   string
	ResolvedAt  *string
	Attempts    []ErrorAttempt
}

// ErrorAttempt 表示一次错误尝试
type ErrorAttempt struct {
	ID         int
	ErrorID    int
	AttemptNum int
	Action     string
	Result     string
	Reason     *string
	CreatedAt  string
}

// Add 添加一个错误
func (s *ErrorService) Add(summary, severity, ctx, fingerprint string) (*Error, error) {
	if severity == "" {
		severity = "medium"
	}
	if severity != "low" && severity != "medium" && severity != "high" {
		return nil, fmt.Errorf("无效严重级别: %s（可选: low, medium, high）", severity)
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

	var ctxPtr, fpPtr *string
	if ctx != "" {
		ctxPtr = &ctx
	}
	if fingerprint != "" {
		fpPtr = &fingerprint
	}

	result, err := s.db.Exec(
		"INSERT INTO error (sprint, phase_id, fingerprint, severity, summary, context) VALUES (?, ?, ?, ?, ?, ?)",
		p.CurrentSprint, phaseID, fpPtr, severity, summary, ctxPtr,
	)
	if err != nil {
		return nil, fmt.Errorf("添加错误失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return &Error{
		ID:       int(id),
		Sprint:   p.CurrentSprint,
		Severity: severity,
		Summary:  summary,
		Context:  ctxPtr,
		Status:   "active",
	}, nil
}

// AddAttempt 添加一次错误尝试
func (s *ErrorService) AddAttempt(errorID int, action, result, reason string) (*ErrorAttempt, error) {
	if result != "fail" && result != "resolved" {
		return nil, fmt.Errorf("无效结果: %s（可选: fail, resolved）", result)
	}

	// 获取当前最大 attempt_num
	var maxAttempt int
	s.db.QueryRow(
		"SELECT COALESCE(MAX(attempt_num), 0) FROM error_attempt WHERE error_id = ?", errorID,
	).Scan(&maxAttempt)

	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}

	res, err := s.db.Exec(
		"INSERT INTO error_attempt (error_id, attempt_num, action, result, reason) VALUES (?, ?, ?, ?, ?)",
		errorID, maxAttempt+1, action, result, reasonPtr,
	)
	if err != nil {
		return nil, fmt.Errorf("添加错误尝试失败: %w", err)
	}

	// 如果是 resolved，更新错误状态
	if result == "resolved" {
		now := time.Now().Format("2006-01-02 15:04:05")
		s.db.Exec("UPDATE error SET status = 'resolved', resolved_at = ? WHERE id = ?", now, errorID)
	}

	id, _ := res.LastInsertId()
	return &ErrorAttempt{
		ID:         int(id),
		ErrorID:    errorID,
		AttemptNum: maxAttempt + 1,
		Action:     action,
		Result:     result,
		Reason:     reasonPtr,
	}, nil
}

// Resolve 直接解决一个错误
func (s *ErrorService) Resolve(errorID int, resolution, rootCause string) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	var rootCausePtr *string
	if rootCause != "" {
		rootCausePtr = &rootCause
	}

	_, err := s.db.Exec(
		"UPDATE error SET status = 'resolved', root_cause = ?, resolved_at = ? WHERE id = ?",
		rootCausePtr, now, errorID,
	)
	if err != nil {
		return fmt.Errorf("解决错误失败: %w", err)
	}

	// 记录最终解决方案作为最后一次 attempt
	s.AddAttempt(errorID, resolution, "resolved", "")

	return nil
}

// List 列出错误
func (s *ErrorService) List(activeOnly bool) ([]Error, error) {
	query := `SELECT id, sprint, phase_id, fingerprint, severity, summary, context, 
	          root_cause, status, created_at, resolved_at FROM error`
	if activeOnly {
		query += " WHERE status = 'active'"
	}
	query += " ORDER BY created_at DESC"

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询错误失败: %w", err)
	}
	defer rows.Close()

	var errors []Error
	for rows.Next() {
		var e Error
		if err := rows.Scan(&e.ID, &e.Sprint, &e.PhaseID, &e.Fingerprint, &e.Severity,
			&e.Summary, &e.Context, &e.RootCause, &e.Status, &e.CreatedAt, &e.ResolvedAt); err != nil {
			return nil, err
		}
		errors = append(errors, e)
	}

	// 加载每个错误的尝试链
	for i := range errors {
		attempts, err := s.getAttempts(errors[i].ID)
		if err == nil {
			errors[i].Attempts = attempts
		}
	}

	return errors, nil
}

func (s *ErrorService) getAttempts(errorID int) ([]ErrorAttempt, error) {
	rows, err := s.db.Query(
		"SELECT id, error_id, attempt_num, action, result, reason, created_at FROM error_attempt WHERE error_id = ? ORDER BY attempt_num",
		errorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attempts []ErrorAttempt
	for rows.Next() {
		var a ErrorAttempt
		if err := rows.Scan(&a.ID, &a.ErrorID, &a.AttemptNum, &a.Action, &a.Result, &a.Reason, &a.CreatedAt); err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}
	return attempts, nil
}
