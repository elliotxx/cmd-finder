package styles_test

import (
	"os"
	"testing"

	"github.com/elliotxx/cmd-finder/internal/styles"
)

func TestMain(m *testing.M) {
	// 确保每个测试开始前主题都是浅色
	styles.SetTheme("light")
	code := m.Run()
	os.Exit(code)
}

func TestThemeExists(t *testing.T) {
	// 测试 Theme 结构体是否存在
	theme := styles.Theme{}
	_ = theme
}

func TestLightThemeExists(t *testing.T) {
	// 测试 LightTheme 是否存在
	theme := styles.LightTheme
	if theme.Name != "light" {
		t.Errorf("Expected theme name 'light', got '%s'", theme.Name)
	}
}

func TestDarkThemeExists(t *testing.T) {
	// 测试 DarkTheme 是否存在
	theme := styles.DarkTheme
	if theme.Name != "dark" {
		t.Errorf("Expected theme name 'dark', got '%s'", theme.Name)
	}
}

func TestGetCurrentTheme(t *testing.T) {
	// 先确保是浅色主题
	styles.SetTheme("light")

	// 测试 GetCurrentTheme 函数
	theme := styles.GetCurrentTheme()
	// 默认应该是浅色主题
	if theme.Name != "light" {
		t.Errorf("Expected default theme to be 'light', got '%s'", theme.Name)
	}
}

func TestToggleTheme(t *testing.T) {
	// 先确保是浅色主题
	styles.SetTheme("light")

	// 切换到暗色主题
	newTheme := styles.ToggleTheme()
	if newTheme.Name != "dark" {
		t.Errorf("Expected theme to be 'dark' after toggle, got '%s'", newTheme.Name)
	}

	// 再次切换回浅色主题
	newTheme = styles.ToggleTheme()
	if newTheme.Name != "light" {
		t.Errorf("Expected theme to be 'light' after second toggle, got '%s'", newTheme.Name)
	}

	// 验证 GetCurrentTheme 返回当前主题
	current := styles.GetCurrentTheme()
	if current.Name != "light" {
		t.Errorf("Expected GetCurrentTheme to return 'light', got '%s'", current.Name)
	}
}

func TestThemeColorsExist(t *testing.T) {
	// 验证主题颜色字段都存在
	light := styles.LightTheme
	dark := styles.DarkTheme

	// 检查浅色主题颜色字段
	if light.Foreground == "" {
		t.Error("LightTheme.Foreground is empty")
	}
	if light.Background == "" {
		t.Error("LightTheme.Background is empty")
	}
	if light.SelectedBg == "" {
		t.Error("LightTheme.SelectedBg is empty")
	}
	if light.SelectedFg == "" {
		t.Error("LightTheme.SelectedFg is empty")
	}
	if light.Muted == "" {
		t.Error("LightTheme.Muted is empty")
	}
	if light.Secondary == "" {
		t.Error("LightTheme.Secondary is empty")
	}

	// 检查暗色主题颜色字段
	if dark.Foreground == "" {
		t.Error("DarkTheme.Foreground is empty")
	}
	if dark.Background == "" {
		t.Error("DarkTheme.Background is empty")
	}
	if dark.SelectedBg == "" {
		t.Error("DarkTheme.SelectedBg is empty")
	}
	if dark.SelectedFg == "" {
		t.Error("DarkTheme.SelectedFg is empty")
	}
	if dark.Muted == "" {
		t.Error("DarkTheme.Muted is empty")
	}
	if dark.Secondary == "" {
		t.Error("DarkTheme.Secondary is empty")
	}
}
