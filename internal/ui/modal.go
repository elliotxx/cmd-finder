package ui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/elliotxx/cmd-finder/internal/styles"
)

// ModalModel 模态对话框模型
//
// 提供模态对话框的创建、配置和渲染功能。
// 模态对话框支持：
//   - 自定义标题、内容和页脚
//   - 主题感知的样式渲染
//   - 尺寸自适应
type ModalModel struct {
	title      string  // 模态框标题
	content    string  // 模态框主体内容
	footer     string  // 模态框页脚文本
	width      int     // 模态框宽度
	height     int     // 模态框高度
	scrollPos  int     // 滚动位置
	isOpen     bool    // 是否打开
}

// ModalDimensions 模态框尺寸结构
type ModalDimensions struct {
	Width  int // 模态框宽度
	Height int // 模态框高度
}

// NewModal 创建模态对话框
//
// title: 模态框标题
// 返回: 初始化的 ModalModel，默认尺寸为 60x15
func NewModal(title string) ModalModel {
	return ModalModel{
		title:      title,
		content:    "",
		footer:     "",
		width:      60,
		height:     15,
		scrollPos:  0,
		isOpen:     true,
	}
}

// NewModalWithContent 创建模态对话框并设置内容
//
// title:   模态框标题
// content: 模态框主体内容
// footer:  模态框页脚文本
// width:   模态框宽度
// height:  模态框高度
// 返回: 配置好的 ModalModel
func NewModalWithContent(title, content, footer string, width, height int) ModalModel {
	m := NewModal(title)
	m.SetContent(content)
	m.SetFooter(footer)
	m.SetDimensions(width, height)
	return m
}

// SetContent 设置模态框内容
func (m *ModalModel) SetContent(content string) {
	m.content = content
}

// SetFooter 设置页脚文本
func (m *ModalModel) SetFooter(footer string) {
	m.footer = footer
}

// SetDimensions 设置模态框尺寸
func (m *ModalModel) SetDimensions(width, height int) {
	m.width = width
	m.height = height
}

// Close 关闭模态框
func (m *ModalModel) Close() {
	m.isOpen = false
}

// Open 打开模态框
func (m *ModalModel) Open() {
	m.isOpen = true
}

// IsOpen 检查模态框是否打开
func (m *ModalModel) IsOpen() bool {
	return m.isOpen
}

// Toggle 切换模态框状态
func (m *ModalModel) Toggle() {
	m.isOpen = !m.isOpen
}

// ScrollDown 向下滚动
func (m *ModalModel) ScrollDown() {
	m.scrollPos++
}

// ScrollUp 向上滚动
func (m *ModalModel) ScrollUp() {
	if m.scrollPos > 0 {
		m.scrollPos--
	}
}

// PageDown 向下翻页
func (m *ModalModel) PageDown() {
	m.scrollPos += 5
}

// PageUp 向上翻页
func (m *ModalModel) PageUp() {
	m.scrollPos -= 5
	if m.scrollPos < 0 {
		m.scrollPos = 0
	}
}

// ScrollToTop 滚动到顶部
func (m *ModalModel) ScrollToTop() {
	m.scrollPos = 0
}

// ScrollToBottom 滚动到底部
func (m *ModalModel) ScrollToBottom() {
	lines := strings.Split(m.content, "\n")
	m.scrollPos = slices.Max([]int{len(lines) - m.height + 4, 0})
}

// View 渲染模态对话框
func (m ModalModel) View() string {
	if !m.isOpen {
		return ""
	}

	theme := styles.GetCurrentTheme()
	borderColor := theme.Muted

	// 计算内容区域宽度（减去边框和 padding）
	contentWidth := slices.Max([]int{m.width - 4, 10})

	// 渲染边框
	borderStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(m.width).
		Height(m.height).
		UnsetBackground()

	// 构建内容
	var content strings.Builder

	// 标题行
	titleStyle := lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true)
	content.WriteString(titleStyle.Render(" "+m.title+" "))
	content.WriteString("\n\n")

	// 主体内容
	bodyContent := m.content
	if len(bodyContent) > contentWidth*m.height {
		// 截断超长内容
		lines := strings.Split(bodyContent, "\n")
		maxLines := m.height - 4
		if len(lines) > maxLines {
			bodyContent = strings.Join(lines[:maxLines], "\n")
		}
	}
	content.WriteString(bodyContent)

	// 页脚
	footerStyle := lipgloss.NewStyle().
		Foreground(theme.Muted)
	content.WriteString("\n\n")
	content.WriteString(footerStyle.Render(" "+m.footer))

	return borderStyle.Render(content.String())
}

// ViewWithMargins 渲染带居中边距的模态对话框
//
// terminalW: 终端宽度
// terminalH: 终端高度
// 返回: 居中显示的模态框内容（从终端顶部开始渲染）
func (m ModalModel) ViewWithMargins(terminalW, terminalH int) string {
	if !m.isOpen {
		return ""
	}

	theme := styles.GetCurrentTheme()
	borderColor := theme.Muted

	// 计算居中位置
	marginH := (terminalW - m.width) / 2
	marginV := (terminalH - m.height) / 2
	if marginH < 0 {
		marginH = 0
	}
	if marginV < 0 {
		marginV = 0
	}

	// 使用 MarginLeft 水平定位
	borderStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(m.width).
		Height(m.height).
		MarginLeft(marginH).
		Padding(1, 2)

	// 构建内容
	var content strings.Builder

	// 标题
	titleStyle := lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true)
	content.WriteString(titleStyle.Render(m.title))
	content.WriteString("\n\n")

	// 内容
	content.WriteString(m.content)

	// 页脚
	if m.footer != "" {
		footerStyle := lipgloss.NewStyle().
			Foreground(theme.Muted)
		content.WriteString("\n\n")
		content.WriteString(footerStyle.Render(m.footer))
	}

	// 渲染模态框
	modal := borderStyle.Render(content.String())

	// 垂直定位：从终端顶部开始，先添加换行符
	// 然后渲染模态框
	// 最后填充空格覆盖下面的内容
	var result strings.Builder

	// 顶部换行（垂直居中）
	result.WriteString(strings.Repeat("\n", marginV))

	// 模态框
	result.WriteString(modal)
	result.WriteString("\n")

	// 底部填充（覆盖下面的内容）
	fillLines := terminalH - marginV - m.height
	for i := 0; i < fillLines; i++ {
		result.WriteString(strings.Repeat(" ", terminalW))
		result.WriteString("\n")
	}

	return result.String()
}
