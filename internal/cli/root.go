package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/trynewthin/prwd/internal/core"
	"github.com/trynewthin/prwd/internal/db"
	"github.com/trynewthin/prwd/internal/render"
)

var rootCmd = &cobra.Command{
	Use:   "prwd",
	Short: "PRWD - Plan and Review with Database",
	Long:  "AI Agent 的项目记忆系统。通过结构化数据库管理项目上下文、任务计划和错误追踪。",
}

// Execute 执行根命令
func Execute() error {
	return rootCmd.Execute()
}

// getProjectDB 获取项目数据库连接
func getProjectDB() (*db.DB, error) {
	return db.OpenProject()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(briefCmd)
	rootCmd.AddCommand(phaseCmd)
	rootCmd.AddCommand(logCmd)
	rootCmd.AddCommand(decideCmd)
	rootCmd.AddCommand(errorCmd)
	rootCmd.AddCommand(ctxCmd)
	rootCmd.AddCommand(searchCmd)
}

// ═══ init 命令 ═══

var initCmd = &cobra.Command{
	Use:   "init [goal]",
	Short: "初始化项目计划",
	Long:  "在当前目录创建 .agent/prwd.db 并初始化计划",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := db.InitProject()
		if err != nil {
			return err
		}
		defer d.Close()

		phases, _ := cmd.Flags().GetStringSlice("phases")
		goal := args[0]

		svc := core.NewPlanService(d)
		if err := svc.Init(goal, phases); err != nil {
			return err
		}

		fmt.Println(render.Success(fmt.Sprintf("计划已创建: %s", goal)))
		if len(phases) > 0 {
			fmt.Printf("  📋 %d 个阶段已添加\n", len(phases))
		}
		return nil
	},
}

func init() {
	initCmd.Flags().StringSliceP("phases", "p", nil, "初始阶段列表（逗号分隔）")
}

// ═══ status 命令 ═══

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "查看当前任务状态",
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		planSvc := core.NewPlanService(d)
		plan, err := planSvc.Get()
		if err != nil {
			return err
		}

		phaseSvc := core.NewPhaseService(d)
		phases, err := phaseSvc.List()
		if err != nil {
			return err
		}

		// 标题
		fmt.Println(render.Header(fmt.Sprintf("📋 %s | Sprint %d", plan.Goal, plan.CurrentSprint)))

		// 阶段列表
		for _, ph := range phases {
			isCurrent := ph.Status == "active"
			fmt.Println(render.PhaseStatus(ph.Seq, ph.Title, ph.Status, isCurrent))
		}

		// 统计
		brief, _ := planSvc.Brief()
		if brief != nil {
			fmt.Println(render.Header(""))
			fmt.Printf("  📝 %d findings | ❌ %d errors (%d active) | 🎯 %d decisions\n",
				brief.FindingCount, brief.TotalErrors, brief.ActiveErrors, brief.DecisionCount)
		}

		return nil
	},
}

// ═══ brief 命令 ═══

var briefCmd = &cobra.Command{
	Use:   "brief",
	Short: "速览：项目上下文 + 任务状态（Agent 恢复用）",
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		planSvc := core.NewPlanService(d)
		brief, err := planSvc.Brief()
		if err != nil {
			return err
		}

		// 项目上下文
		if len(brief.Contexts) > 0 {
			fmt.Println(render.Section("PROJECT"))

			// 先输出 critical 约束
			var stacks, criticals []core.ContextItem
			for _, c := range brief.Contexts {
				if c.Category == "stack" {
					stacks = append(stacks, c)
				}
				if c.Priority == "critical" {
					criticals = append(criticals, c)
				}
			}

			// Stack 行
			if len(stacks) > 0 {
				parts := make([]string, len(stacks))
				for i, s := range stacks {
					parts[i] = s.Value
				}
				fmt.Printf("  Stack: %s\n", joinParts(parts))
			}

			// Critical 约束
			for _, c := range criticals {
				if c.Category != "stack" {
					fmt.Println(render.ContextLine(c.Category, c.Key, c.Value, c.Priority))
				}
			}
		}

		// 任务状态
		fmt.Println(render.Section("TASK"))
		fmt.Printf("  Goal: %s\n", brief.Goal)
		fmt.Printf("  Progress: %s (%s)\n", brief.PhaseProgress, brief.CurrentPhase)
		fmt.Printf("  Errors: %d active, %d resolved\n", brief.ActiveErrors, brief.ResolvedErrors)
		if brief.LastDecision != "" {
			fmt.Printf("  Last Decision: %s\n", brief.LastDecision)
		}

		return nil
	},
}

func joinParts(parts []string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += " | "
		}
		result += p
	}
	return result
}
