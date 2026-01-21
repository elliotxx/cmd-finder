package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Colors 定义颜色方案
var (
	// 主色调
	PrimaryColor   = lipgloss.Color("86")  // 青色
	SecondaryColor = lipgloss.Color("98")  // 紫色
	AccentColor    = lipgloss.Color("226") // 粉色

	// 功能色
	SuccessColor = lipgloss.Color("46")  // 绿色
	WarningColor = lipgloss.Color("226") // 黄色
	ErrorColor   = lipgloss.Color("196") // 红色
	MutedColor   = lipgloss.Color("245") // 灰色

	// 背景色
	BgPrimary   = lipgloss.Color("235")
	BgSecondary = lipgloss.Color("238")
	BgHighlight = lipgloss.Color("240")
)

// Styles 定义所有样式
var (
	// Title 标题样式
	Title = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor).
			Padding(0, 1)

	// Header 头部样式
	Header = lipgloss.NewStyle().
			Foreground(SecondaryColor).
			Bold(true).
			Padding(0, 1)

	// Border 边框样式
	Border = lipgloss.NewStyle().
			Foreground(MutedColor).
			Bold(true)

	// SearchBox 搜索框样式
	SearchBox = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white")).
			Background(BgHighlight).
			Padding(0, 1)

	// SearchActive 激活的搜索框样式
	SearchActive = lipgloss.NewStyle().
			Foreground(AccentColor).
			Background(BgPrimary).
			Padding(0, 1).
			Bold(true)

	// NormalItem 普通列表项样式
	NormalItem = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white")).
			Padding(0, 1)

	// SelectedItem 选中的列表项样式
	SelectedItem = lipgloss.NewStyle().
			Foreground(AccentColor).
			Background(BgHighlight).
			Padding(0, 1).
			Bold(true)

	// DimmedItem 暗淡的列表项样式
	DimmedItem = lipgloss.NewStyle().
			Foreground(MutedColor).
			Padding(0, 1)

	// CategoryLabel 分类标签样式
	CategoryLabel = lipgloss.NewStyle().
			Foreground(SecondaryColor).
			Padding(0, 1)

	// CategoryActive 激活的分类样式
	CategoryActive = lipgloss.NewStyle().
			Foreground(AccentColor).
			Background(BgHighlight).
			Padding(0, 1).
			Bold(true)

	// HelpText 帮助文本样式
	HelpText = lipgloss.NewStyle().
			Foreground(MutedColor).
			Padding(0, 1)

	// DetailLabel 详情标签样式
	DetailLabel = lipgloss.NewStyle().
			Foreground(SecondaryColor).
			Bold(true).
			Width(15)

	// DetailValue 详情值样式
	DetailValue = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white"))

	// Success 成功样式
	Success = lipgloss.NewStyle().
			Foreground(SuccessColor).
			Bold(true)

	// Error 错误样式
	Error = lipgloss.NewStyle().
			Foreground(ErrorColor).
			Bold(true)

	// Spinner 加载动画样式
	Spinner = lipgloss.NewStyle().
			Foreground(PrimaryColor)

	// Count 计数样式
	Count = lipgloss.NewStyle().
			Foreground(MutedColor).
			Padding(0, 1)
)

// Icon 图标定义
type Icon struct {
	External   string
	Builtin    string
	Symlink    string
	Directory  string
	Search     string
	Help       string
	Loading    string
	Success    string
	Error      string
	Info       string
	File       string
	Path       string
	Size       string
	Mode       string
	Type       string
	Clock      string
	Command    string
}

// Icons 图标集合
var Icons = Icon{
	External:  "📦",
	Builtin:   "⚡",
	Symlink:   "🔗",
	Directory: "📁",
	Search:    "🔍",
	Help:      "❓",
	Loading:   "⏳",
	Success:   "✓",
	Error:     "✗",
	Info:      "ℹ️ ",
	File:      "📄",
	Path:      "🛤️ ",
	Size:      "📏",
	Mode:      "🔐",
	Type:      "🏷️ ",
	Clock:     "🕐",
	Command:   "💻",
}
