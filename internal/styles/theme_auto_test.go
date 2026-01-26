package styles

import (
	"os"
	"testing"
)

func TestDetectThemeFromTerminal_EmptyColorFGBG(t *testing.T) {
	// 保存原始值
	original := os.Getenv("COLORFGBG")
	defer os.Setenv("COLORFGBG", original)

	// 测试空值
	os.Setenv("COLORFGBG", "")
	result := DetectThemeFromTerminal()
	if result != "unknown" {
		t.Errorf("Expected 'unknown' for empty COLORFGBG, got '%s'", result)
	}
}

func TestDetectThemeFromTerminal_DarkBackground(t *testing.T) {
	original := os.Getenv("COLORFGBG")
	defer os.Setenv("COLORFGBG", original)

	// 暗色背景：15;0 表示亮色前景/暗色背景
	os.Setenv("COLORFGBG", "15;0")
	result := DetectThemeFromTerminal()
	if result != "dark" {
		t.Errorf("Expected 'dark' for COLORFGBG='15;0', got '%s'", result)
	}
}

func TestDetectThemeFromTerminal_LightBackground(t *testing.T) {
	original := os.Getenv("COLORFGBG")
	defer os.Setenv("COLORFGBG", original)

	// 亮色背景：0;15 表示暗色前景/亮色背景
	os.Setenv("COLORFGBG", "0;15")
	result := DetectThemeFromTerminal()
	if result != "light" {
		t.Errorf("Expected 'light' for COLORFGBG='0;15', got '%s'", result)
	}
}

func TestDetectThemeFromTerminal_ThreePartFormat(t *testing.T) {
	original := os.Getenv("COLORFGBG")
	defer os.Setenv("COLORFGBG", original)

	// 三值格式：0;15;0
	os.Setenv("COLORFGBG", "0;15;0")
	result := DetectThemeFromTerminal()
	if result != "light" {
		t.Errorf("Expected 'light' for COLORFGBG='0;15;0', got '%s'", result)
	}
}

func TestDetectThemeFromTerminal_UnknownTerminal(t *testing.T) {
	original := os.Getenv("COLORFGBG")
	originalProgram := os.Getenv("TERM_PROGRAM")
	defer func() {
		os.Setenv("COLORFGBG", original)
		os.Setenv("TERM_PROGRAM", originalProgram)
	}()

	// WezTerm 没有设置 COLORFGBG
	os.Setenv("COLORFGBG", "")
	os.Setenv("TERM_PROGRAM", "WezTerm")
	result := DetectThemeFromTerminal()
	if result != "unknown" {
		t.Errorf("Expected 'unknown' for WezTerm without COLORFGBG, got '%s'", result)
	}
}
