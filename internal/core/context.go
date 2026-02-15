package core

import (
	"fmt"

	"github.com/trynewthin/prwd/internal/db"
)

// ContextItem 表示一条上下文
type ContextItem struct {
	ID        int
	Category  string
	Key       string
	Value     string
	Priority  string
	CreatedAt string
	UpdatedAt string
}

// ContextService 管理项目上下文
type ContextService struct {
	db *db.DB
}

func NewContextService(d *db.DB) *ContextService {
	return &ContextService{db: d}
}

// Set 设置上下文（upsert）
func (s *ContextService) Set(category, key, value, priority string) error {
	validCategories := map[string]bool{
		"stack": true, "convention": true, "constraint": true,
		"preference": true, "architecture": true,
	}
	if !validCategories[category] {
		return fmt.Errorf("无效分类: %s（可选: stack, convention, constraint, preference, architecture）", category)
	}
	if priority == "" {
		priority = "normal"
	}
	if priority != "normal" && priority != "critical" {
		return fmt.Errorf("无效优先级: %s（可选: normal, critical）", priority)
	}

	_, err := s.db.Exec(
		`INSERT INTO context (category, key, value, priority)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(category, key) DO UPDATE SET
		   value = excluded.value,
		   priority = excluded.priority,
		   updated_at = datetime('now', 'localtime')`,
		category, key, value, priority,
	)
	if err != nil {
		return fmt.Errorf("设置上下文失败: %w", err)
	}
	return nil
}

// Remove 移除上下文
func (s *ContextService) Remove(category, key string) error {
	result, err := s.db.Exec("DELETE FROM context WHERE category = ? AND key = ?", category, key)
	if err != nil {
		return fmt.Errorf("移除上下文失败: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("上下文 %s/%s 不存在", category, key)
	}
	return nil
}

// List 列出所有上下文
func (s *ContextService) List(category string) ([]ContextItem, error) {
	query := "SELECT id, category, key, value, priority, created_at, updated_at FROM context"
	var args []any

	if category != "" {
		query += " WHERE category = ?"
		args = append(args, category)
	}
	query += " ORDER BY priority DESC, category, key"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询上下文失败: %w", err)
	}
	defer rows.Close()

	var items []ContextItem
	for rows.Next() {
		var c ContextItem
		if err := rows.Scan(&c.ID, &c.Category, &c.Key, &c.Value, &c.Priority, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, nil
}

// GetCritical 获取所有 critical 级别的上下文
func (s *ContextService) GetCritical() ([]ContextItem, error) {
	rows, err := s.db.Query(
		"SELECT id, category, key, value, priority, created_at, updated_at FROM context WHERE priority = 'critical' ORDER BY category, key",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ContextItem
	for rows.Next() {
		var c ContextItem
		if err := rows.Scan(&c.ID, &c.Category, &c.Key, &c.Value, &c.Priority, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, nil
}
