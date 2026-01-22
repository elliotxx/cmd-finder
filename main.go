package main

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/elliotxx/cmd-finder/internal/cmdfinder"
)

func main() {
	// 创建模型
	model := cmdfinder.NewModel()

	// 创建程序
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // 使用备用屏幕
		tea.WithMouseCellMotion(), // 启用鼠标支持
	)

	// 运行
	if _, err := p.Run(); err != nil {
		printError("程序运行出错", err)
		os.Exit(1)
	}
}

// printError 打印错误信息
func printError(prefix string, err error) {
	errorStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("196")).
		Padding(1, 2)

	text := errorStyle.Render(prefix + ": " + err.Error())
	os.Stderr.WriteString(text + "\n")
}
