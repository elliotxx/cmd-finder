package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/elliotxx/cmd-finder/internal/styles"
)

// NewTextInput 创建并配置主题适配的文本输入框
func NewTextInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Focus()
	ti.Prompt = styles.Icons.Search + " "
	ti.CharLimit = 256

	// 应用主题样式到光标
	theme := styles.GetCurrentTheme()
	ti.Cursor.Style = lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true)

	return ti
}

// NewSpinner 创建并配置主题适配的加载动画
func NewSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot

	// 应用主题颜色
	theme := styles.GetCurrentTheme()
	s.Style = lipgloss.NewStyle().Foreground(theme.Highlight)

	return s
}

// SpinnerStyleFromTheme 根据主题返回 spinner 样式
func SpinnerStyleFromTheme() lipgloss.Style {
	theme := styles.GetCurrentTheme()
	return lipgloss.NewStyle().Foreground(theme.Highlight)
}

// GlobalKeyMap 全局快捷键映射
type GlobalKeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Enter   key.Binding
	Escape  key.Binding
	Tab     key.Binding
	Help    key.Binding
	Refresh key.Binding
	Theme   key.Binding
	Search  key.Binding
}

// DefaultKeyMap 默认全局快捷键
var DefaultKeyMap = GlobalKeyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up", "ctrl+p"),
		key.WithHelp("k/↑", "向上移动"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down", "ctrl+n"),
		key.WithHelp("j/↓", "向下移动"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter", "l"),
		key.WithHelp("enter/l", "查看详情"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc", "q", "ctrl+c"),
		key.WithHelp("esc/q", "返回/退出"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "切换分类"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "帮助"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "刷新"),
	),
	Theme: key.NewBinding(
		key.WithKeys("ctrl+t"),
		key.WithHelp("ctrl+t", "切换主题"),
	),
	Search: key.NewBinding(
		key.WithKeys("/", "ctrl+f"),
		key.WithHelp("/", "搜索"),
	),
}

// ScrollbarModel 自定义滚动条模型
type ScrollbarModel struct {
	position      float64 // 0.0 - 1.0
	contentHeight int
	visibleHeight int
	show          bool
	width         int
}

// NewScrollbar 创建新的滚动条
func NewScrollbar() ScrollbarModel {
	return ScrollbarModel{
		position:      0,
		contentHeight: 0,
		visibleHeight: 24,
		show:          false,
		width:         1,
	}
}

// SetContentHeight 设置内容高度
func (s *ScrollbarModel) SetContentHeight(h int) {
	s.contentHeight = h
	s.updateVisibility()
}

// SetPosition 设置滚动位置 (0.0 - 1.0)
func (s *ScrollbarModel) SetPosition(p float64) {
	if p < 0 {
		p = 0
	} else if p > 1 {
		p = 1
	}
	s.position = p
}

// Position 获取当前滚动位置
func (s ScrollbarModel) Position() float64 {
	return s.position
}

// SetVisibleHeight 设置可视区域高度
func (s *ScrollbarModel) SetVisibleHeight(h int) {
	s.visibleHeight = h
	s.updateVisibility()
}

// updateVisibility 更新滚动条可见性
func (s *ScrollbarModel) updateVisibility() {
	s.show = s.contentHeight > s.visibleHeight && s.visibleHeight > 0
}

// View 返回滚动条渲染结果
func (s ScrollbarModel) View() string {
	if !s.show || s.visibleHeight <= 0 {
		return ""
	}

	theme := styles.GetCurrentTheme()
	trackColor := theme.Muted

	// 计算滑块高度
	viewRatio := float64(s.visibleHeight) / float64(s.contentHeight)
	if viewRatio > 1 {
		viewRatio = 1
	}
	thumbHeight := int(float64(s.visibleHeight) * viewRatio)
	if thumbHeight < 1 {
		thumbHeight = 1
	}

	// 计算滑块位置
	trackLength := s.visibleHeight - thumbHeight
	thumbPos := int(float64(trackLength) * s.position)

	// 构建滚动条（使用 Unicode 块字符）
	var result strings.Builder
	for i := 0; i < s.visibleHeight; i++ {
		if i >= thumbPos && i < thumbPos+thumbHeight {
			// 滑块部分 - 使用深色块
			result.WriteString("▓")
		} else {
			// 轨道部分 - 使用浅色块
			result.WriteString("░")
		}
	}

	return lipgloss.NewStyle().
		Foreground(trackColor).
		Render(result.String())
}
