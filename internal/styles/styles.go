package styles

import (
	"os"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
)

// ThemeMode 主题模式
type ThemeMode string

const (
	ThemeLight ThemeMode = "light"
	ThemeDark  ThemeMode = "dark"
	ThemeAuto  ThemeMode = "auto"
)

// DetectThemeFromTerminal 检测终端主题
// 返回 "light", "dark" 或 "unknown"
func DetectThemeFromTerminal() string {
	// 方法 1: COLORFGBG (macOS Terminal, iTerm2)
	// 格式: "foreground;background" 或 "foreground;background;color_mode"
	// 颜色值: 0=黑, 7/15=白
	// 常见模式:
	//   "15;0" - 亮色前景/深色背景 → 暗色主题
	//   "0;15" - 深色前景/亮色背景 → 亮色主题
	//   "0;15;0" - 三值格式，第二个值是背景色
	if colorfgbg := os.Getenv("COLORFGBG"); colorfgbg != "" {
		parts := strings.Split(colorfgbg, ";")
		if len(parts) >= 2 {
			// 两值格式：取第二个值
			// 三值格式：也取第二个值（背景色）
			bg := strings.TrimSpace(parts[1])
			if bg == "0" || bg == "8" {
				return "dark"
			}
			if bg == "15" || bg == "7" {
				return "light"
			}
		}
	}

	// 方法 2: Apple Terminal 背景颜色检测
	if termProgram := os.Getenv("TERM_PROGRAM"); termProgram == "Apple_Terminal" {
		// macOS Terminal 默认使用系统主题设置
		// 可以通过读取 plist 获取，但较复杂
		// 默认返回 unknown，让用户手动选择
		return "unknown"
	}

	// 方法 3: iTerm2
	if termProgram := os.Getenv("TERM_PROGRAM"); termProgram == "iTerm.app" {
		// iTerm2 也使用 COLORFGBG，如果上面的方法没检测到
		// 可以尝试通过 AppleScript 查询
		return "unknown"
	}

	// 无法检测，返回 unknown
	return "unknown"
}

// Theme 主题配置
type Theme struct {
	Name          string
	Foreground    lipgloss.Color
	Background    lipgloss.Color
	SelectedBg    lipgloss.Color
	SelectedFg    lipgloss.Color
	Highlight     lipgloss.Color
	Accent        lipgloss.Color
	Border        lipgloss.Color
	Muted         lipgloss.Color
	Secondary     lipgloss.Color
	Description   string
}

// 主题状态管理
var (
	currentTheme Theme
	themeMu      sync.RWMutex
	themeName    string = "light" // 默认浅色主题
)

// LightTheme 浅色主题
var LightTheme = Theme{
	Name:        "light",
	Foreground:  lipgloss.Color("#1A1A1A"),  // 深灰文字
	Background:  lipgloss.Color("#FFFFFF"),  // 纯白背景
	SelectedBg:  lipgloss.Color("#E8E8E8"),  // 浅灰选中背景
	SelectedFg:  lipgloss.Color("#000000"),  // 黑色选中文字
	Highlight:   lipgloss.Color("#0066CC"),  // 蓝色高亮
	Accent:      lipgloss.Color("#FF6B6B"),  // 珊瑚红强调
	Border:      lipgloss.Color("#CCCCCC"),  // 灰色边框
	Muted:       lipgloss.Color("#888888"),  // 灰色暗淡文字
	Secondary:   lipgloss.Color("#7B68EE"),  // 紫色次要色
	Description: "浅色主题 - 默认",
}

// DarkTheme 暗色主题
var DarkTheme = Theme{
	Name:        "dark",
	Foreground:  lipgloss.Color("#E0E0E0"),  // 浅灰白文字
	Background:  lipgloss.Color("#1E1E1E"),  // 深灰背景
	SelectedBg:  lipgloss.Color("#333333"),  // 中灰选中背景
	SelectedFg:  lipgloss.Color("#FFFFFF"),  // 白色选中文字
	Highlight:   lipgloss.Color("#4DA6FF"),  // 亮蓝高亮
	Accent:      lipgloss.Color("#FF8A8A"),  // 浅红强调
	Border:      lipgloss.Color("#444444"),  // 深灰边框
	Muted:       lipgloss.Color("#777777"),  // 灰色暗淡文字
	Secondary:   lipgloss.Color("#9370DB"),  // 紫色次要色
	Description: "暗色主题",
}

// GetCurrentTheme 获取当前主题
func GetCurrentTheme() Theme {
	themeMu.RLock()
	defer themeMu.RUnlock()
	return currentTheme
}

// ToggleTheme 切换主题，返回新主题
func ToggleTheme() Theme {
	themeMu.Lock()
	defer themeMu.Unlock()

	if themeName == "light" {
		themeName = "dark"
		currentTheme = DarkTheme
	} else {
		themeName = "light"
		currentTheme = LightTheme
	}

	return currentTheme
}

// SetTheme 设置指定主题
func SetTheme(name string) {
	themeMu.Lock()
	defer themeMu.Unlock()

	themeName = name
	if name == "dark" {
		currentTheme = DarkTheme
	} else {
		currentTheme = LightTheme
	}
}

// GetThemeName 获取当前主题名称
func GetThemeName() string {
	themeMu.RLock()
	defer themeMu.RUnlock()
	return themeName
}

// init 初始化默认主题
func init() {
	currentTheme = LightTheme
}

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

// Theme-aware style functions

// GetTitleStyle 获取标题样式
func GetTitleStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(theme.Highlight).
		Padding(0, 1)
}

// GetHeaderStyle 获取头部样式
func GetHeaderStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Secondary).
		Bold(true).
		Padding(0, 1)
}

// GetBorderStyle 获取边框样式
func GetBorderStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Border).
		Bold(true)
}

// GetSearchBoxStyle 获取搜索框样式
func GetSearchBoxStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Foreground).
		Background(theme.SelectedBg).
		Padding(0, 1)
}

// GetSearchActiveStyle 获取激活的搜索框样式
func GetSearchActiveStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Accent).
		Background(theme.Background).
		Padding(0, 1).
		Bold(true)
}

// GetNormalItemStyle 获取普通列表项样式
func GetNormalItemStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Foreground).
		Padding(0, 1)
}

// GetSelectedItemStyle 获取选中的列表项样式
func GetSelectedItemStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.SelectedFg).
		Background(theme.SelectedBg).
		Padding(0, 1).
		Bold(true)
}

// GetDimmedItemStyle 获取暗淡的列表项样式
func GetDimmedItemStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Muted).
		Padding(0, 1)
}

// GetCategoryLabelStyle 获取分类标签样式
func GetCategoryLabelStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Highlight).
		Padding(0, 1)
}

// GetCategoryActiveStyle 获取激活的分类样式
func GetCategoryActiveStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Accent).
		Background(theme.SelectedBg).
		Padding(0, 1).
		Bold(true)
}

// GetHelpTextStyle 获取帮助文本样式
func GetHelpTextStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	// 使用次要颜色以提高对比度，而不是暗淡颜色
	return lipgloss.NewStyle().
		Foreground(theme.Secondary).
		Padding(0, 1)
}

// GetDetailLabelStyle 获取详情标签样式
func GetDetailLabelStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Highlight).
		Bold(true).
		Width(15)
}

// GetDetailValueStyle 获取详情值样式
func GetDetailValueStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Foreground)
}

// GetSpinnerStyle 获取加载动画样式
func GetSpinnerStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Highlight)
}

// GetCountStyle 获取计数样式
func GetCountStyle() lipgloss.Style {
	theme := GetCurrentTheme()
	return lipgloss.NewStyle().
		Foreground(theme.Muted).
		Padding(0, 1)
}

// GetSuccessStyle 获取成功样式
func GetSuccessStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(SuccessColor).
		Bold(true)
}

// GetErrorStyle 获取错误样式
func GetErrorStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(ErrorColor).
		Bold(true)
}

// GetThemeColorCode 获取主题颜色的 ANSI 转义序列
// 用于纯文本渲染（避免 LipGLoss 的渲染伪影）
func GetThemeColorCode(color lipgloss.Color) string {
	// 暗色主题颜色映射
	darkThemeColors := map[string]string{
		"#1E1E1E": "40", // Background
		"#E0E0E0": "37", // Foreground
		"#333333": "44", // SelectedBg
		"#FFFFFF": "47", // SelectedFg
		"#4DA6FF": "34", // Highlight
		"#FF8A8A": "31", // Accent
		"#444444": "90", // Border
		"#777777": "90", // Muted
		"#9370DB": "38;5;93", // Secondary (紫色)
	}

	// 亮色主题颜色映射
	lightThemeColors := map[string]string{
		"#FFFFFF": "47", // Background
		"#1A1A1A": "30", // Foreground
		"#E8E8E8": "44", // SelectedBg
		"#000000": "47", // SelectedFg
		"#0066CC": "34", // Highlight
		"#FF6B6B": "31", // Accent
		"#CCCCCC": "90", // Border
		"#888888": "90", // Muted
		"#7B68EE": "38;5;104", // Secondary (紫蓝色)
	}

	// 检测当前主题
	currentTheme := GetCurrentTheme()
	isDark := currentTheme.Background == DarkTheme.Background

	colorStr := string(color)
	if isDark {
		if code, ok := darkThemeColors[colorStr]; ok {
			return "\033[" + code + "m"
		}
	} else {
		if code, ok := lightThemeColors[colorStr]; ok {
			return "\033[" + code + "m"
		}
	}

	// 默认返回灰色
	return "\033[38;5;240m"
}
