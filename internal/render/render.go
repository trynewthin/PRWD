package render

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

var (
	bold    = color.New(color.Bold).SprintFunc()
	green   = color.New(color.FgGreen).SprintFunc()
	red     = color.New(color.FgRed).SprintFunc()
	yellow  = color.New(color.FgYellow).SprintFunc()
	cyan    = color.New(color.FgCyan).SprintFunc()
	magenta = color.New(color.FgMagenta).SprintFunc()
	dim     = color.New(color.Faint).SprintFunc()
)

// StatusIcon 返回状态对应的图标
func StatusIcon(status string) string {
	switch status {
	case "done":
		return green("✅")
	case "active":
		return yellow("🔄")
	case "pending":
		return dim("⏳")
	default:
		return "?"
	}
}

// SeverityIcon 返回严重级别图标
func SeverityIcon(severity string) string {
	switch severity {
	case "high":
		return red("🔴")
	case "medium":
		return yellow("🟡")
	case "low":
		return dim("🟢")
	default:
		return "⚪"
	}
}

// Header 打印标题
func Header(title string) string {
	line := strings.Repeat("━", 36)
	return fmt.Sprintf("%s\n%s", bold(title), dim(line))
}

// Section 打印分区标题
func Section(title string) string {
	return fmt.Sprintf("\n%s %s %s", dim("==="), bold(title), dim("==="))
}

// Success 成功消息
func Success(msg string) string {
	return fmt.Sprintf("%s %s", green("✅"), msg)
}

// Error 错误消息
func Error(msg string) string {
	return fmt.Sprintf("%s %s", red("❌"), msg)
}

// Warning 警告消息
func Warning(msg string) string {
	return fmt.Sprintf("%s %s", yellow("⚠️"), msg)
}

// Info 信息消息
func Info(msg string) string {
	return fmt.Sprintf("%s %s", cyan("📝"), msg)
}

// Stat 统计项
func Stat(label string, value any) string {
	return fmt.Sprintf("%s %v", dim(label+":"), value)
}

// PhaseStatus 格式化阶段状态行
func PhaseStatus(seq int, title, status string, isCurrent bool) string {
	icon := StatusIcon(status)
	marker := ""
	if isCurrent {
		marker = cyan(" ← 当前")
	}
	return fmt.Sprintf("  %s Phase %d: %s%s", icon, seq, title, marker)
}

// ErrorLine 格式化错误行
func ErrorLine(id int, severity, summary, status string) string {
	sIcon := SeverityIcon(severity)
	sLabel := strings.ToUpper(severity[:1]) + severity[1:]
	statusStr := ""
	if status == "resolved" {
		statusStr = green(" (resolved)")
	}
	return fmt.Sprintf("  %s ERR-%03d [%s] %s%s", sIcon, id, sLabel, summary, statusStr)
}

// ContextLine 格式化上下文行
func ContextLine(category, key, value, priority string) string {
	if priority == "critical" {
		return fmt.Sprintf("  %s %s/%s: %s", red("⚠️"), magenta(category), key, bold(value))
	}
	return fmt.Sprintf("  %s %s/%s: %s", dim("·"), dim(category), key, value)
}
