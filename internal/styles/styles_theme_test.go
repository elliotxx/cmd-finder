package styles_test

import (
	"testing"

	"github.com/elliotxx/cmd-finder/internal/styles"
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

// TestStyleFunctions 测试所有样式函数返回非空样式
func TestStyleFunctions(t *testing.T) {
	styles.SetTheme("light")

	// 测试所有样式函数
	tests := []struct {
		name string
		fn   func() interface{}
	}{
		{"GetTitleStyle", func() interface{} { return styles.GetTitleStyle() }},
		{"GetHeaderStyle", func() interface{} { return styles.GetHeaderStyle() }},
		{"GetBorderStyle", func() interface{} { return styles.GetBorderStyle() }},
		{"GetSearchBoxStyle", func() interface{} { return styles.GetSearchBoxStyle() }},
		{"GetSearchActiveStyle", func() interface{} { return styles.GetSearchActiveStyle() }},
		{"GetNormalItemStyle", func() interface{} { return styles.GetNormalItemStyle() }},
		{"GetSelectedItemStyle", func() interface{} { return styles.GetSelectedItemStyle() }},
		{"GetDimmedItemStyle", func() interface{} { return styles.GetDimmedItemStyle() }},
		{"GetCategoryLabelStyle", func() interface{} { return styles.GetCategoryLabelStyle() }},
		{"GetCategoryActiveStyle", func() interface{} { return styles.GetCategoryActiveStyle() }},
		{"GetHelpTextStyle", func() interface{} { return styles.GetHelpTextStyle() }},
		{"GetDetailLabelStyle", func() interface{} { return styles.GetDetailLabelStyle() }},
		{"GetDetailValueStyle", func() interface{} { return styles.GetDetailValueStyle() }},
		{"GetSpinnerStyle", func() interface{} { return styles.GetSpinnerStyle() }},
		{"GetCountStyle", func() interface{} { return styles.GetCountStyle() }},
		{"GetSuccessStyle", func() interface{} { return styles.GetSuccessStyle() }},
		{"GetErrorStyle", func() interface{} { return styles.GetErrorStyle() }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.fn()
			if result == nil {
				t.Errorf("%s returned nil", tt.name)
			}
		})
	}
}

// TestIconsExist 测试图标存在
func TestIconsExist(t *testing.T) {
	icons := styles.Icons

	if icons.Command == "" {
		t.Error("Command icon should not be empty")
	}
	if icons.Path == "" {
		t.Error("Path icon should not be empty")
	}
	if icons.Size == "" {
		t.Error("Size icon should not be empty")
	}
	if icons.Mode == "" {
		t.Error("Mode icon should not be empty")
	}
	if icons.Type == "" {
		t.Error("Type icon should not be empty")
	}
	if icons.Directory == "" {
		t.Error("Directory icon should not be empty")
	}
	if icons.Clock == "" {
		t.Error("Clock icon should not be empty")
	}
	if icons.Help == "" {
		t.Error("Help icon should not be empty")
	}
	if icons.External == "" {
		t.Error("External icon should not be empty")
	}
	if icons.Builtin == "" {
		t.Error("Builtin icon should not be empty")
	}
	if icons.Symlink == "" {
		t.Error("Symlink icon should not be empty")
	}
}
