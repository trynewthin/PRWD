package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/trynewthin/prwd/internal/core"
	"github.com/trynewthin/prwd/internal/render"
)

// ═══ ctx 命令组 ═══

var ctxCmd = &cobra.Command{
	Use:   "ctx",
	Short: "管理项目上下文",
}

var ctxSetCmd = &cobra.Command{
	Use:   "set [category] [key] [value]",
	Short: "设置上下文 (category: stack|convention|constraint|preference|architecture)",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		priority, _ := cmd.Flags().GetString("priority")

		svc := core.NewContextService(d)
		if err := svc.Set(args[0], args[1], args[2], priority); err != nil {
			return err
		}
		fmt.Println(render.Success(fmt.Sprintf("%s/%s = %s", args[0], args[1], args[2])))
		return nil
	},
}

var ctxListCmd = &cobra.Command{
	Use:   "list [category]",
	Short: "列出上下文",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		category := ""
		if len(args) > 0 {
			category = args[0]
		}

		svc := core.NewContextService(d)
		items, err := svc.List(category)
		if err != nil {
			return err
		}

		if len(items) == 0 {
			fmt.Println("  (无上下文记录)")
			return nil
		}

		for _, c := range items {
			fmt.Println(render.ContextLine(c.Category, c.Key, c.Value, c.Priority))
		}
		return nil
	},
}

var ctxRemoveCmd = &cobra.Command{
	Use:   "remove [category] [key]",
	Short: "移除上下文",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, err := getProjectDB()
		if err != nil {
			return err
		}
		defer d.Close()

		svc := core.NewContextService(d)
		if err := svc.Remove(args[0], args[1]); err != nil {
			return err
		}
		fmt.Println(render.Success(fmt.Sprintf("已移除 %s/%s", args[0], args[1])))
		return nil
	},
}

func init() {
	ctxSetCmd.Flags().String("priority", "normal", "优先级 (normal|critical)")
	ctxCmd.AddCommand(ctxSetCmd)
	ctxCmd.AddCommand(ctxListCmd)
	ctxCmd.AddCommand(ctxRemoveCmd)
}
