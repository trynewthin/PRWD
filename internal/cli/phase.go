package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/trynewthin/prwd/internal/core"
	"github.com/trynewthin/prwd/internal/render"
)

// ═══ phase 命令组 ═══

var phaseCmd = &cobra.Command{
	Use:   "phase",
	Short: "管理项目阶段",
}

var phaseAddCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "添加一个新阶段",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		svc := core.NewPhaseService(d)
		ph, err := svc.Add(args[0])
		if err != nil {
			return err
		}
		fmt.Println(render.Success(fmt.Sprintf("Phase %d: %s", ph.Seq, ph.Title)))
		return nil
	},
}

var phaseUpdateCmd = &cobra.Command{
	Use:   "set [seq] [status]",
	Short: "更新阶段状态 (pending|active|done)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		var seq int
		if _, err := fmt.Sscanf(args[0], "%d", &seq); err != nil {
			return fmt.Errorf("阶段编号必须是数字: %s", args[0])
		}

		svc := core.NewPhaseService(d)
		if err := svc.UpdateStatus(seq, args[1]); err != nil {
			return err
		}

		icon := render.StatusIcon(args[1])
		fmt.Printf("%s Phase %d → %s\n", icon, seq, args[1])

		// 如果标记为 done，提示下一个阶段
		if args[1] == "done" {
			if next, err := svc.Current(); err == nil {
				fmt.Printf("  ▸ Next: Phase %d (%s)\n", next.Seq, next.Title)
			}
		}
		return nil
	},
}

var phaseListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有阶段",
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		svc := core.NewPhaseService(d)
		phases, err := svc.List()
		if err != nil {
			return err
		}

		if len(phases) == 0 {
			fmt.Println("  (无阶段)")
			return nil
		}

		for _, ph := range phases {
			isCurrent := ph.Status == "active"
			fmt.Println(render.PhaseStatus(ph.Seq, ph.Title, ph.Status, isCurrent))
		}
		return nil
	},
}

func init() {
	phaseCmd.AddCommand(phaseAddCmd)
	phaseCmd.AddCommand(phaseUpdateCmd)
	phaseCmd.AddCommand(phaseListCmd)
}
