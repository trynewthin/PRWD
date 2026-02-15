package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/trynewthin/prwd/internal/core"
	"github.com/trynewthin/prwd/internal/render"
)

// ═══ log 命令 ═══

var logCmd = &cobra.Command{
	Use:   "log [content]",
	Short: "记录一条发现",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		svc := core.NewLogService(d)
		entry, err := svc.Add("finding", args[0], "")
		if err != nil {
			return err
		}
		fmt.Println(render.Info(fmt.Sprintf("LOG-%03d: %s", entry.ID, args[0])))
		return nil
	},
}

// ═══ decide 命令 ═══

var decideCmd = &cobra.Command{
	Use:   "decide [what] [why]",
	Short: "记录一个决策及其理由",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		svc := core.NewLogService(d)
		entry, err := svc.Add("decision", args[0], args[1])
		if err != nil {
			return err
		}
		fmt.Println(render.Success(fmt.Sprintf("DEC-%03d: %s (因为: %s)", entry.ID, args[0], args[1])))
		return nil
	},
}

// ═══ error 命令组 ═══

var errorCmd = &cobra.Command{
	Use:   "error [summary]",
	Short: "记录一个错误",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		severity, _ := cmd.Flags().GetString("severity")
		ctx, _ := cmd.Flags().GetString("context")
		fp, _ := cmd.Flags().GetString("fingerprint")

		svc := core.NewErrorService(d)
		e, err := svc.Add(args[0], severity, ctx, fp)
		if err != nil {
			return err
		}
		fmt.Println(render.ErrorLine(e.ID, e.Severity, e.Summary, e.Status))
		return nil
	},
}

var errorAttemptCmd = &cobra.Command{
	Use:   "attempt [error-id] [action]",
	Short: "为错误添加一次尝试",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		var errorID int
		if _, err := fmt.Sscanf(args[0], "%d", &errorID); err != nil {
			return fmt.Errorf("错误 ID 必须是数字: %s", args[0])
		}

		result, _ := cmd.Flags().GetString("result")
		reason, _ := cmd.Flags().GetString("reason")

		svc := core.NewErrorService(d)
		a, err := svc.AddAttempt(errorID, args[1], result, reason)
		if err != nil {
			return err
		}

		icon := "❌"
		if a.Result == "resolved" {
			icon = "✅"
		}
		fmt.Printf("  %s ERR-%03d Attempt %d: %s → %s\n", icon, errorID, a.AttemptNum, a.Action, a.Result)
		return nil
	},
}

var errorResolveCmd = &cobra.Command{
	Use:   "resolve [error-id] [resolution]",
	Short: "解决一个错误",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		var errorID int
		if _, err := fmt.Sscanf(args[0], "%d", &errorID); err != nil {
			return fmt.Errorf("错误 ID 必须是数字: %s", args[0])
		}

		rootCause, _ := cmd.Flags().GetString("root-cause")

		svc := core.NewErrorService(d)
		if err := svc.Resolve(errorID, args[1], rootCause); err != nil {
			return err
		}
		fmt.Println(render.Success(fmt.Sprintf("ERR-%03d resolved", errorID)))
		if rootCause != "" {
			fmt.Printf("  Root Cause: %s\n", rootCause)
		}
		return nil
	},
}

var errorListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有错误",
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		activeOnly, _ := cmd.Flags().GetBool("active")

		svc := core.NewErrorService(d)
		errors, err := svc.List(activeOnly)
		if err != nil {
			return err
		}

		if len(errors) == 0 {
			fmt.Println("  (无错误记录)")
			return nil
		}

		for _, e := range errors {
			fmt.Println(render.ErrorLine(e.ID, e.Severity, e.Summary, e.Status))
			for _, a := range e.Attempts {
				icon := "❌"
				if a.Result == "resolved" {
					icon = "✅"
				}
				reason := ""
				if a.Reason != nil {
					reason = fmt.Sprintf(" (%s)", *a.Reason)
				}
				fmt.Printf("    └ Attempt %d: %s → %s%s%s\n", a.AttemptNum, a.Action, icon, a.Result, reason)
			}
			if e.RootCause != nil {
				fmt.Printf("    └ Root Cause: %s\n", *e.RootCause)
			}
		}
		return nil
	},
}

func init() {
	errorCmd.Flags().String("severity", "medium", "严重级别 (low|medium|high)")
	errorCmd.Flags().String("context", "", "上下文 (file:line)")
	errorCmd.Flags().String("fingerprint", "", "错误指纹标识")

	errorAttemptCmd.Flags().String("result", "fail", "结果 (fail|resolved)")
	errorAttemptCmd.Flags().String("reason", "", "失败原因")

	errorResolveCmd.Flags().String("root-cause", "", "根本原因")

	errorListCmd.Flags().Bool("active", false, "只显示未解决的错误")

	errorCmd.AddCommand(errorAttemptCmd)
	errorCmd.AddCommand(errorResolveCmd)
	errorCmd.AddCommand(errorListCmd)
}
