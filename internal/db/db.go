package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 包装 sql.DB，提供 PRWD 专用方法
type DB struct {
	*sql.DB
	Path string
}

// OpenProject 打开项目级数据库
// 从 CWD 向上查找 prwd.db
func OpenProject() (*DB, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("获取工作目录失败: %w", err)
	}
	dbPath, err := findProjectDB(cwd)
	if err != nil {
		return nil, err
	}
	return open(dbPath)
}

// InitProject 在 CWD 初始化项目数据库
func InitProject() (*DB, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("获取工作目录失败: %w", err)
	}
	dbPath := filepath.Join(cwd, "prwd.db")
	return open(dbPath)
}

// OpenGlobal 打开全局数据库（和二进制同目录的 config.db）
func OpenGlobal() (*DB, error) {
	dir, err := executableDir()
	if err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "config.db")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建全局目录失败: %w", err)
	}
	return open(dbPath)
}

func open(dbPath string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	}
	for _, p := range pragmas {
		if _, err := sqlDB.Exec(p); err != nil {
			sqlDB.Close()
			return nil, fmt.Errorf("设置 PRAGMA 失败: %w", err)
		}
	}

	d := &DB{DB: sqlDB, Path: dbPath}
	if err := d.migrate(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}
	return d, nil
}

// findProjectDB 从 startDir 向上查找 prwd.db
func findProjectDB(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}
	for {
		dbPath := filepath.Join(dir, "prwd.db")
		if _, err := os.Stat(dbPath); err == nil {
			return dbPath, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("未找到 prwd.db（请先运行 prwd init）")
		}
		dir = parent
	}
}

// executableDir 返回当前二进制文件所在目录
func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取二进制路径失败: %w", err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("解析符号链接失败: %w", err)
	}
	return filepath.Dir(exe), nil
}

// ProjectRoot 从数据库路径推导项目根目录
func (d *DB) ProjectRoot() string {
	return filepath.Dir(d.Path)
}
