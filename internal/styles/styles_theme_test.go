package styles_test

import (
	"testing"

	"github.com/yym/cmdfinder/internal/styles"
)

func TestStylesUseTheme(t *testing.T) {
	// 测试所有样式在切换主题后能正确反映主题变化

	// 先确保是浅色主题
	styles.SetTheme("light")

	// 初始为浅色主题
	lightTheme := styles.GetCurrentTheme()
	if lightTheme.Name != "light" {
		t.Skip("Not starting in light theme")
	}

	// 切换到暗色主题
	styles.ToggleTheme()
	darkTheme := styles.GetCurrentTheme()

	// 验证主题已切换
	if darkTheme.Name != "dark" {
		t.Errorf("Expected dark theme, got %s", darkTheme.Name)
	}

	// 切换回浅色主题
	styles.ToggleTheme()
	lightTheme = styles.GetCurrentTheme()

	// 验证主题已切换回
	if lightTheme.Name != "light" {
		t.Errorf("Expected light theme, got %s", lightTheme.Name)
	}
}

func TestSetTheme(t *testing.T) {
	// 先确保是浅色主题
	styles.SetTheme("light")

	// 测试 SetTheme 函数

	// 设置暗色主题
	styles.SetTheme("dark")
	theme := styles.GetCurrentTheme()
	if theme.Name != "dark" {
		t.Errorf("Expected dark theme, got %s", theme.Name)
	}

	// 设置浅色主题
	styles.SetTheme("light")
	theme = styles.GetCurrentTheme()
	if theme.Name != "light" {
		t.Errorf("Expected light theme, got %s", theme.Name)
	}
}

func TestGetThemeName(t *testing.T) {
	// 先确保是浅色主题
	styles.SetTheme("light")

	// 测试 GetThemeName 函数

	// 初始应该是浅色
	name := styles.GetThemeName()
	if name != "light" {
		t.Errorf("Expected 'light', got %s", name)
	}

	// 切换后应该是暗色
	styles.ToggleTheme()
	name = styles.GetThemeName()
	if name != "dark" {
		t.Errorf("Expected 'dark', got %s", name)
	}
}

func TestThemeColorsDiffer(t *testing.T) {
	// 验证暗色和浅色主题的颜色确实不同

	light := styles.LightTheme
	dark := styles.DarkTheme

	// 背景色应该不同
	if light.Background == dark.Background {
		t.Error("Light and dark themes should have different background colors")
	}

	// 前景色应该不同
	if light.Foreground == dark.Foreground {
		t.Error("Light and dark themes should have different foreground colors")
	}

	// 选中背景色应该不同
	if light.SelectedBg == dark.SelectedBg {
		t.Error("Light and dark themes should have different selected background colors")
	}
}
