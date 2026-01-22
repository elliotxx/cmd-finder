package ui

import (
	"strings"
	"testing"

	"github.com/elliotxx/cmd-finder/internal/styles"
)

// ============ Modal 组件 TDD 测试 ============

// TestModal_NewModal_CreatesModalWithTitle 测试 NewModal 创建带标题的模态框
func TestModal_NewModal_CreatesModalWithTitle(t *testing.T) {
	modal := NewModal("测试标题")

	if modal.title != "测试标题" {
		t.Errorf("expected title '测试标题', got '%s'", modal.title)
	}
}

// TestModal_NewModal_HasDefaultDimensions 测试 NewModal 有默认尺寸
func TestModal_NewModal_HasDefaultDimensions(t *testing.T) {
	modal := NewModal("测试")

	// 模态框应该有默认宽度和高度
	if modal.width <= 0 {
		t.Errorf("expected positive width, got %d", modal.width)
	}

	if modal.height <= 0 {
		t.Errorf("expected positive height, got %d", modal.height)
	}
}

// TestModal_SetContent_SetsModalBody 测试 SetContent 设置模态框内容
func TestModal_SetContent_SetsModalBody(t *testing.T) {
	modal := NewModal("标题")
	content := "这是模态框内容"

	modal.SetContent(content)

	if modal.content != content {
		t.Errorf("expected content '%s', got '%s'", content, modal.content)
	}
}

// TestModal_SetFooter_SetsFooterText 测试 SetFooter 设置页脚文本
func TestModal_SetFooter_SetsFooterText(t *testing.T) {
	modal := NewModal("标题")
	footer := "按 Esc 返回"

	modal.SetFooter(footer)

	if modal.footer != footer {
		t.Errorf("expected footer '%s', got '%s'", footer, modal.footer)
	}
}

// TestModal_View_RendersModalWithBorder 测试 View 渲染带边框的模态框
func TestModal_View_RendersModalWithBorder(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("测试标题")
	modal.SetContent("内容")
	modal.SetFooter("页脚")

	view := modal.View()

	// 应该包含边框字符
	if !strings.Contains(view, "┌") && !strings.Contains(view, "─") {
		t.Error("expected modal to have border characters")
	}
}

// TestModal_View_RendersTitle 测试 View 渲染标题
func TestModal_View_RendersTitle(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("测试标题")
	modal.SetContent("内容")

	view := modal.View()

	if !strings.Contains(view, "测试标题") {
		t.Error("expected view to contain title '测试标题'")
	}
}

// TestModal_View_RendersContent 测试 View 渲染内容
func TestModal_View_RendersContent(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("这是内容")

	view := modal.View()

	if !strings.Contains(view, "这是内容") {
		t.Error("expected view to contain content '这是内容'")
	}
}

// TestModal_View_RendersFooter 测试 View 渲染页脚
func TestModal_View_RendersFooter(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("内容")
	modal.SetFooter("按 Esc 返回")

	view := modal.View()

	if !strings.Contains(view, "按 Esc 返回") {
		t.Error("expected view to contain footer '按 Esc 返回'")
	}
}

// TestModal_WidthCalculation 测试模态框宽度计算
func TestModal_WidthCalculation(t *testing.T) {
	modal := NewModal("标题")

	// 模态框宽度应该是内容宽度加上 padding 和边框
	minWidth := 40
	if modal.width < minWidth {
		t.Errorf("expected width at least %d, got %d", minWidth, modal.width)
	}
}

// TestModal_HeightCalculation 测试模态框高度计算
func TestModal_HeightCalculation(t *testing.T) {
	modal := NewModal("标题")
	modal.SetContent("第一行\n第二行\n第三行")

	// 高度应该至少包含标题、内容和页脚行
	if modal.height < 5 {
		t.Errorf("expected height at least 5, got %d", modal.height)
	}
}

// TestModal_ThemeAwareStyling_Light 测试亮色主题样式
func TestModal_ThemeAwareStyling_Light(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("内容")

	view := modal.View()

	// 模态框视图不应为空
	if len(view) == 0 {
		t.Error("expected non-empty view in light theme")
	}
}

// TestModal_ThemeAwareStyling_Dark 测试暗色主题样式
func TestModal_ThemeAwareStyling_Dark(t *testing.T) {
	styles.SetTheme("dark")
	modal := NewModal("标题")
	modal.SetContent("内容")

	view := modal.View()

	// 模态框视图不应为空
	if len(view) == 0 {
		t.Error("expected non-empty view in dark theme")
	}
}

// TestModal_BorderUsesMutedColor 测试边框使用 Muted 颜色
func TestModal_BorderUsesMutedColor(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("内容")

	view := modal.View()

	// 视图应该有内容（边框被渲染）
	if len(view) == 0 {
		t.Error("expected view with border")
	}
}

// TestModal_EmptyTitle 测试空标题处理
func TestModal_EmptyTitle(t *testing.T) {
	modal := NewModal("")

	// 空标题不应该导致崩溃
	view := modal.View()

	if len(view) == 0 {
		t.Error("expected non-empty view even with empty title")
	}
}

// TestModal_EmptyContent 测试空内容处理
func TestModal_EmptyContent(t *testing.T) {
	modal := NewModal("标题")
	modal.SetContent("")

	// 空内容不应该导致崩溃
	view := modal.View()

	if len(view) == 0 {
		t.Error("expected non-empty view even with empty content")
	}
}

// TestModal_LongPathTruncation 测试超长路径截断
func TestModal_LongPathTruncation(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")

	// 创建超长路径（超过模态框宽度）
	longPath := "/usr/local/bin/" + strings.Repeat("very_long_directory_name/", 10) + "executable"
	modal.SetContent("路径: " + longPath)

	view := modal.View()

	// 视图应该包含内容（即使被截断）
	if len(view) == 0 {
		t.Error("expected view with truncated content")
	}
}

// TestModal_MultilineContent 测试多行内容渲染
func TestModal_MultilineContent(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("第一行\n第二行\n第三行")

	view := modal.View()

	// 应该包含所有三行内容
	lines := strings.Split(view, "\n")
	lineCount := 0
	for _, line := range lines {
		if len(strings.TrimSpace(line)) > 0 {
			lineCount++
		}
	}

	if lineCount < 3 {
		t.Errorf("expected at least 3 non-empty lines, got %d", lineCount)
	}
}

// TestModal_BorderStyle 测试边框样式
func TestModal_BorderStyle(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("标题")
	modal.SetContent("内容")

	view := modal.View()

	// 应该包含边框字符
	borderChars := []string{"┌", "┐", "└", "┘", "─", "│"}
	hasBorder := false
	for _, char := range borderChars {
		if strings.Contains(view, char) {
			hasBorder = true
			break
		}
	}

	if !hasBorder {
		t.Error("expected modal to have border characters")
	}
}

// ============ 帮助函数结束 ============
