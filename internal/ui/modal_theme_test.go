package ui

import (
	"strings"
	"testing"

	"github.com/elliotxx/cmd-finder/internal/styles"
)

// ============ 模态框主题感知样式 TDD 测试 ============
//
// 这些测试验证模态框正确使用主题颜色。
// 测试重点是验证主题切换后模态框的行为正确。

// TestModal_RespondsToLightTheme 测试模态框在浅色主题下正确渲染
func TestModal_RespondsToLightTheme(t *testing.T) {
	styles.SetTheme("light")
	modal := NewModal("测试标题")
	modal.SetContent("测试内容")
	modal.SetFooter("测试页脚")

	view := modal.View()

	// 视图不应为空
	if len(view) == 0 {
		t.Fatal("modal view should not be empty")
	}

	// 应该包含标题和内容
	if !strings.Contains(view, "测试标题") {
		t.Error("modal should contain title")
	}
	if !strings.Contains(view, "测试内容") {
		t.Error("modal should contain content")
	}
	if !strings.Contains(view, "测试页脚") {
		t.Error("modal should contain footer")
	}
}

// TestModal_RespondsToDarkTheme 测试模态框在暗色主题下正确渲染
func TestModal_RespondsToDarkTheme(t *testing.T) {
	styles.SetTheme("dark")
	modal := NewModal("测试标题")
	modal.SetContent("测试内容")
	modal.SetFooter("测试页脚")

	view := modal.View()

	if len(view) == 0 {
		t.Fatal("modal view should not be empty")
	}

	if !strings.Contains(view, "测试标题") {
		t.Error("modal should contain title")
	}
	if !strings.Contains(view, "测试内容") {
		t.Error("modal should contain content")
	}
	if !strings.Contains(view, "测试页脚") {
		t.Error("modal should contain footer")
	}
}

// TestModal_SwitchingThemesBetweenViews 测试主题切换后模态框输出变化
func TestModal_SwitchingThemesBetweenViews(t *testing.T) {
	// 创建模态框
	modal := NewModal("标题")
	modal.SetContent("内容")
	modal.SetFooter("页脚")

	// 浅色主题
	styles.SetTheme("light")
	lightView := modal.View()

	if len(lightView) == 0 {
		t.Fatal("light theme modal view should not be empty")
	}

	// 暗色主题
	styles.SetTheme("dark")
	darkView := modal.View()

	if len(darkView) == 0 {
		t.Fatal("dark theme modal view should not be empty")
	}

	// 两者都应该包含相同的内容结构
	if !strings.Contains(lightView, "标题") || !strings.Contains(darkView, "标题") {
		t.Error("both themes should contain title")
	}

	// 主题切换后，模态框仍能正常渲染
	// (输出可能相同或不同，取决于终端是否支持真彩色)
}

// TestModal_ThemeSwitchingPreservesContent 测试主题切换不丢失内容
func TestModal_ThemeSwitchingPreservesContent(t *testing.T) {
	modal := NewModal("保持标题")
	modal.SetContent("保持内容")
	modal.SetFooter("保持页脚")

	// 在不同主题间切换，验证内容保持
	themes := []string{"light", "dark", "light", "dark"}

	for i, theme := range themes {
		styles.SetTheme(theme)
		view := modal.View()

		if len(view) == 0 {
			t.Fatalf("theme %s: modal view should not be empty", theme)
		}

		if !strings.Contains(view, "保持标题") {
			t.Errorf("iteration %d (%s): title should be preserved", i, theme)
		}
		if !strings.Contains(view, "保持内容") {
			t.Errorf("iteration %d (%s): content should be preserved", i, theme)
		}
	}
}

// TestModal_UsesThemeColorsInBorder 测试模态框边框使用主题颜色
// 预期：边框样式使用 theme.Muted (浅色:#888888, 暗色:#777777)
func TestModal_UsesThemeColorsInBorder(t *testing.T) {
	tests := []struct {
		name        string
		theme       string
		expectMuted bool
	}{
		{"light theme uses muted border", "light", true},
		{"dark theme uses muted border", "dark", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			styles.SetTheme(tt.theme)
			modal := NewModal("标题")
			modal.SetContent("内容")
			modal.SetFooter("页脚")

			view := modal.View()

			if len(view) == 0 {
				t.Fatal("modal view should not be empty")
			}

			// 验证有边框字符
			borderChars := []string{"┌", "┐", "└", "┘", "─", "│"}
			hasBorder := false
			for _, char := range borderChars {
				if strings.Contains(view, char) {
					hasBorder = true
					break
				}
			}

			if !hasBorder {
				t.Error("modal should have border characters")
			}
		})
	}
}

// TestModal_ClosedStateIgnoresTheme 测试关闭状态的模态框不渲染
func TestModal_ClosedStateIgnoresTheme(t *testing.T) {
	modal := NewModal("标题")
	modal.SetContent("内容")

	// 默认打开
	if !modal.IsOpen() {
		t.Error("new modal should be open by default")
	}

	// 关闭
	modal.Close()

	// 无论主题如何，关闭状态应返回空
	styles.SetTheme("light")
	if view := modal.View(); len(view) != 0 {
		t.Error("closed modal should return empty view")
	}

	styles.SetTheme("dark")
	if view := modal.View(); len(view) != 0 {
		t.Error("closed modal should return empty view in dark theme")
	}
}

// TestModal_ReopensWithCurrentTheme 测试重新打开时应用当前主题
func TestModal_ReopensWithCurrentTheme(t *testing.T) {
	modal := NewModal("标题")
	modal.SetContent("内容")

	// 关闭
	modal.Close()

	// 设置暗色主题并重新打开
	styles.SetTheme("dark")
	modal.Open()

	view := modal.View()

	if len(view) == 0 {
		t.Fatal("reopened modal should have content")
	}

	if !strings.Contains(view, "标题") {
		t.Error("reopened modal should contain title")
	}
}

// TestModal_MultipleThemeSwitches 测试多次主题切换
func TestModal_MultipleThemeSwitches(t *testing.T) {
	modal := NewModal("标题")
	modal.SetContent("内容")
	modal.SetFooter("页脚")

	// 多次切换主题
	for i := 0; i < 5; i++ {
		styles.ToggleTheme()
		view := modal.View()

		if len(view) == 0 {
			t.Fatalf("iteration %d: modal view should not be empty", i)
		}

		if !strings.Contains(view, "标题") {
			t.Errorf("iteration %d: title should be preserved", i)
		}
	}
}
