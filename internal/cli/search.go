package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/trynewthin/prwd/internal/db"
)

// ═══ search 命令 ═══

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "全文搜索计划中的所有内容",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		query := args[0]
		found := false

		// 搜索日志
		logResults, err := searchLogs(d, query)
		if err == nil && len(logResults) > 0 {
			found = true
			fmt.Println("\n📝 Logs:")
			for _, r := range logResults {
				fmt.Printf("  [%s] %s (Sprint %d)\n", r.Type, r.Content, r.Sprint)
			}
		}

		// 搜索错误
		errorResults, err := searchErrors(d, query)
		if err == nil && len(errorResults) > 0 {
			found = true
			fmt.Println("\n❌ Errors:")
			for _, r := range errorResults {
				fmt.Printf("  ERR-%03d [%s] %s (%s)\n", r.ID, r.Severity, r.Summary, r.Status)
			}
		}

		if !found {
			fmt.Printf("  🔍 未找到与 \"%s\" 相关的结果\n", query)
		}

		return nil
	},
}

type logSearchResult struct {
	ID      int
	Sprint  int
	Type    string
	Content string
}

type errorSearchResult struct {
	ID       int
	Sprint   int
	Severity string
	Summary  string
	Status   string
}

func searchLogs(d *db.DB, query string) ([]logSearchResult, error) {
	rows, err := d.Query(
		`SELECT l.id, l.sprint, l.type, l.content
		 FROM log_fts f
		 JOIN log l ON l.id = f.rowid
		 WHERE log_fts MATCH ?
		 ORDER BY l.created_at DESC LIMIT 20`, query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []logSearchResult
	for rows.Next() {
		var r logSearchResult
		if err := rows.Scan(&r.ID, &r.Sprint, &r.Type, &r.Content); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

func searchErrors(d *db.DB, query string) ([]errorSearchResult, error) {
	rows, err := d.Query(
		`SELECT e.id, e.sprint, e.severity, e.summary, e.status
		 FROM error_fts f
		 JOIN error e ON e.id = f.rowid
		 WHERE error_fts MATCH ?
		 ORDER BY e.created_at DESC LIMIT 20`, query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []errorSearchResult
	for rows.Next() {
		var r errorSearchResult
		if err := rows.Scan(&r.ID, &r.Sprint, &r.Severity, &r.Summary, &r.Status); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}
