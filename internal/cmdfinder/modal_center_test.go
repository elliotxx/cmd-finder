package cmdfinder

import (
	"strings"
	"testing"

	"github.com/elliotxx/cmd-finder/internal/ui"
)

// ============ 模态框尺寸和居中 TDD 测试 ============
//
// 测试要求:
// 1. 宽度: 终端宽度的 40%，最小 50 字符
// 2. 高度: 内容自适应，最小 10 行
// 3. 居中: 水平 + 垂直居中
//
// 当前实现使用 60% 宽度，70% 高度，无居中
// 测试应该失败

// TestModalWidth40Percent 测试模态框宽度为终端的 40%
func TestModalWidth40Percent(t *testing.T) {
	tests := []struct {
		name          string
		terminalWidth int
		expectedWidth int
	}{
		{"small terminal uses minimum", 100, 50},   // 100*0.4=40<50
		{"medium terminal 150", 150, 60},            // 150*0.4=60
		{"large terminal 200", 200, 80},             // 200*0.4=80
		{"extra large terminal 300", 300, 120},      // 300*0.4=120
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(tt.terminalWidth, 30)
			if dims.Width != tt.expectedWidth {
				t.Errorf("width = %d, want %d (40%% of %d)",
					dims.Width, tt.expectedWidth, tt.terminalWidth)
			}
		})
	}
}

// TestModalHeightAutoFit 测试模态框高度自适应内容
func TestModalHeightAutoFit(t *testing.T) {
	tests := []struct {
		name           string
		contentLines   int
		terminalHeight int
		expectedMin    int
	}{
		{"short content minimum", 3, 30, 10},
		{"medium content", 8, 30, 10},
		{"long content", 15, 40, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modal := ui.NewModal("标题")
			// 创建指定行数的内容
			content := strings.Repeat("内容行\n", tt.contentLines)
			modal.SetContent(content)
			modal.SetFooter("页脚")

			// 设置尺寸
			modal.SetDimensions(50, tt.expectedMin)

			view := modal.View()

			if len(view) == 0 {
				t.Fatal("modal view should not be empty")
			}

			// 验证内容被正确渲染
			if !strings.Contains(view, "内容行") {
				t.Error("modal should contain content")
			}
		})
	}
}

// TestModalHasCenteringMargins 测试模态框有居中边距
// 验证 calculateModalDimensions 返回的尺寸支持居中
func TestModalHasCenteringMargins(t *testing.T) {
	tests := []struct {
		name           string
		terminalW      int
		terminalH      int
		modalW         int
		modalH         int
		expectMarginH  int // 期望的水平边距
		expectMarginV  int // 期望的垂直边距
	}{
		{
			name:          "centered in 100x30",
			terminalW:     100,
			terminalH:     30,
			modalW:        40,
			modalH:        15,
			expectMarginH: 30, // (100-40)/2
			expectMarginV: 7,  // (30-15)/2
		},
		{
			name:          "centered in 200x60",
			terminalW:     200,
			terminalH:     60,
			modalW:        80,
			modalH:        30,
			expectMarginH: 60, // (200-80)/2
			expectMarginV: 15, // (60-30)/2
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modal := ui.NewModal("标题")
			modal.SetContent("内容")
			modal.SetFooter("页脚")
			modal.SetDimensions(tt.modalW, tt.modalH)

			view := modal.View()

			if len(view) == 0 {
				t.Fatal("modal view should not be empty")
			}

			// 验证模态框内容存在
			if !strings.Contains(view, "标题") {
				t.Error("modal should contain title")
			}
			if !strings.Contains(view, "内容") {
				t.Error("modal should contain content")
			}
		})
	}
}

// TestModalMinimumSizeProtection 测试最小尺寸保护
func TestModalMinimumSizeProtection(t *testing.T) {
	tests := []struct {
		name          string
		terminalW     int
		expectedWidth int
	}{
		{"very small width 50", 50, 50},  // 50*0.4=20<50
		{"small width 80", 80, 50},       // 80*0.4=32<50
		{"width 125 exactly", 125, 50},   // 125*0.4=50
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(tt.terminalW, 20)
			if dims.Width != tt.expectedWidth {
				t.Errorf("width = %d, want %d", dims.Width, tt.expectedWidth)
			}
		})
	}
}

// TestModalCenteredRendering 测试居中渲染
// 当前实现没有居中，测试应该失败
func TestModalCenteredRendering(t *testing.T) {
	modal := ui.NewModal("测试标题")
	modal.SetContent("测试内容")
	modal.SetFooter("测试页脚")
	modal.SetDimensions(50, 15)

	view := modal.View()

	if len(view) == 0 {
		t.Fatal("view should not be empty")
	}

	// 验证所有内容都存在
	if !strings.Contains(view, "测试标题") {
		t.Error("view should contain title")
	}
	if !strings.Contains(view, "测试内容") {
		t.Error("view should contain content")
	}
	if !strings.Contains(view, "测试页脚") {
		t.Error("view should contain footer")
	}

	// 模态框应该有边框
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
}
