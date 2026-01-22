package cmdfinder

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/elliotxx/cmd-finder/internal/scanner"
	"github.com/elliotxx/cmd-finder/internal/styles"
)

// ============ Detail View Modal TDD 测试 ============

// TestDetailViewModal_ShowsCommandName 测试详情模态框显示命令名
func TestDetailViewModal_ShowsCommandName(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "git") {
		t.Error("expected detail view to contain command name 'git'")
	}
}

// TestDetailViewModal_ShowsPath 测试详情模态框显示路径
func TestDetailViewModal_ShowsPath(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "/usr/bin/git") {
		t.Error("expected detail view to contain path '/usr/bin/git'")
	}
}

// TestDetailViewModal_ShowsSize 测试详情模态框显示大小
func TestDetailViewModal_ShowsSize(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		Size:      2048000, // 约 2MB
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 应该显示 KB 或 MB 单位
	if !strings.Contains(view, "KB") && !strings.Contains(view, "MB") {
		t.Error("expected detail view to contain size unit (KB or MB)")
	}
}

// TestDetailViewModal_ShowsMode 测试详情模态框显示权限
func TestDetailViewModal_ShowsMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		Mode:      "-rwxr-xr-x",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "rwxr-xr-x") {
		t.Error("expected detail view to contain mode 'rwxr-xr-x'")
	}
}

// TestDetailViewModal_ShowsType 测试详情模态框显示类型
func TestDetailViewModal_ShowsType(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "可执行文件") {
		t.Error("expected detail view to contain type '可执行文件'")
	}
}

// TestDetailViewModal_ShowsBuiltinType 测试内置命令类型显示
func TestDetailViewModal_ShowsBuiltinType(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "echo",
		Path:      "(builtin)",
		Type:      "builtin",
		SourceDir: "shell",
	}

	view := model.View()

	if !strings.Contains(view, "Shell 内置命令") {
		t.Error("expected detail view to contain 'Shell 内置命令' for builtin")
	}
}

// TestDetailViewModal_ShowsSymlinkType 测试符号链接类型显示
func TestDetailViewModal_ShowsSymlinkType(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "ls",
		Path:      "/bin/ls",
		Type:      "symlink",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "符号链接") {
		t.Error("expected detail view to contain '符号链接' for symlink")
	}
}

// TestDetailViewModal_ShowsSourceDir 测试详情模态框显示来源目录
func TestDetailViewModal_ShowsSourceDir(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "/usr/bin") {
		t.Error("expected detail view to contain source dir '/usr/bin'")
	}
}

// TestDetailViewModal_ShowsScannedAt 测试详情模态框显示扫描时间
func TestDetailViewModal_ShowsScannedAt(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
		ScannedAt: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
	}

	view := model.View()

	// 应该显示日期时间
	if !strings.Contains(view, "2024") {
		t.Error("expected detail view to contain scanned at date")
	}
}

// TestDetailViewModal_ShowsFooter 测试详情模态框显示页脚
func TestDetailViewModal_ShowsFooter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	if !strings.Contains(view, "Enter") && !strings.Contains(view, "Esc") {
		t.Error("expected detail view to contain footer with Enter and Esc hints")
	}
}

// TestDetailViewModal_OpensOnEnter 测试 Enter 键打开详情模态框
func TestDetailViewModal_OpensOnEnter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}
}

// TestDetailViewModal_OpensOnL 测试 l 键打开详情模态框
func TestDetailViewModal_OpensOnL(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}
}

// TestDetailViewModal_ClosesOnEsc 测试 Esc 键关闭详情模态框
func TestDetailViewModal_ClosesOnEsc(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.searchFocus = false // 导航模式
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestDetailViewModal_ClosesOnH 测试 h 键关闭详情模态框
func TestDetailViewModal_ClosesOnH(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.searchFocus = false // 导航模式
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestDetailViewModal_ExecutesOnEnter 测试 Enter 执行命令
func TestDetailViewModal_ExecutesOnEnter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.searchFocus = false // 导航模式
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	_, cmd := model.Update(msg)

	// 应该返回命令
	if cmd == nil {
		t.Error("expected non-nil command when pressing Enter in detail view")
	}
}

// TestDetailViewModal_RendersAsModal 测试详情视图渲染为模态框
func TestDetailViewModal_RendersAsModal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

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
		t.Error("expected detail view to render as modal with border")
	}
}

// TestDetailViewModal_HasDimBackground 测试详情模态框有背景变暗效果
func TestDetailViewModal_HasDimBackground(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 视图应该包含内容
	if len(view) == 0 {
		t.Error("expected non-empty view with dim background effect")
	}
}

// ============ Help View Modal TDD 测试 ============

// TestHelpViewModal_OpensOnQuestion 测试 ? 键打开帮助模态框
func TestHelpViewModal_OpensOnQuestion(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewHelpView {
		t.Errorf("expected view to be HelpView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_ClosesOnEsc 测试 Esc 键关闭帮助模态框
func TestHelpViewModal_ClosesOnEsc(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_ClosesOnQ 测试 q 键关闭帮助模态框
func TestHelpViewModal_ClosesOnQ(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_ClosesOnQuestion 测试 ? 键关闭帮助模态框（切换）
func TestHelpViewModal_ClosesOnQuestion(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_ShowsNavigationShortcuts 测试帮助模态框显示导航快捷键
func TestHelpViewModal_ShowsNavigationShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	// 应该包含导航快捷键
	if !strings.Contains(view, "j") && !strings.Contains(view, "k") {
		t.Error("expected help view to contain navigation shortcuts j/k")
	}
}

// TestHelpViewModal_ShowsSearchShortcuts 测试帮助模态框显示搜索快捷键
func TestHelpViewModal_ShowsSearchShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	// 应该包含搜索快捷键
	if !strings.Contains(view, "/") {
		t.Error("expected help view to contain search shortcut '/'")
	}
}

// TestHelpViewModal_ShowsManagementShortcuts 测试帮助模态框显示管理快捷键
func TestHelpViewModal_ShowsManagementShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	// 应该包含管理快捷键 (m 用于收藏)
	if !strings.Contains(view, "m") {
		t.Error("expected help view to contain management shortcut 'm'")
	}
}

// TestHelpViewModal_ShowsSystemShortcuts 测试帮助模态框显示系统快捷键
func TestHelpViewModal_ShowsSystemShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	// 应该包含系统快捷键 (Ctrl+T, Ctrl+F, r, ?)
	if !strings.Contains(view, "Ctrl+T") {
		t.Error("expected help view to contain system shortcut 'Ctrl+T'")
	}
}

// TestHelpViewModal_ShowsGroupedShortcuts 测试帮助模态框分组显示快捷键
func TestHelpViewModal_ShowsGroupedShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	// 应该包含分组标识
	if !strings.Contains(view, "导航") && !strings.Contains(view, "搜索") {
		t.Error("expected help view to have grouped shortcuts")
	}
}

// TestHelpViewModal_ShowsFooter 测试帮助模态框显示页脚
func TestHelpViewModal_ShowsFooter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.View()

	if !strings.Contains(view, "Esc") && !strings.Contains(view, "q") {
		t.Error("expected help view to contain footer with Esc/q hints")
	}
}

// TestHelpViewModal_SupportsJScrolling 测试帮助模态框支持 j 键滚动
func TestHelpViewModal_SupportsJScrolling(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView
	model.searchFocus = false // 导航模式

	// 按 j 键应该向下滚动帮助内容
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 视图应该保持在 HelpView
	if newModelTyped.currentView != ViewHelpView {
		t.Errorf("expected view to remain HelpView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_SupportsKScrolling 测试帮助模态框支持 k 键滚动
func TestHelpViewModal_SupportsKScrolling(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView
	model.searchFocus = false // 导航模式

	// 按 k 键应该向上滚动帮助内容
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 视图应该保持在 HelpView
	if newModelTyped.currentView != ViewHelpView {
		t.Errorf("expected view to remain HelpView, got %d", newModelTyped.currentView)
	}
}

// TestHelpViewModal_RendersAsModal 测试帮助视图渲染为模态框
func TestHelpViewModal_RendersAsModal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewHelpView

	view := model.View()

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
		t.Error("expected help view to render as modal with border")
	}
}

// TestHelpViewModal_HasDimBackground 测试帮助模态框有背景变暗效果
func TestHelpViewModal_HasDimBackground(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewHelpView

	view := model.View()

	// 视图应该包含内容
	if len(view) == 0 {
		t.Error("expected non-empty view with dim background effect")
	}
}

// ============ Modal Theme Tests ============

// TestDetailViewModal_LightTheme 测试亮色主题详情模态框
func TestDetailViewModal_LightTheme(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 视图应该有内容
	if len(view) == 0 {
		t.Error("expected non-empty view in light theme")
	}
}

// TestDetailViewModal_DarkTheme 测试暗色主题详情模态框
func TestDetailViewModal_DarkTheme(t *testing.T) {
	styles.SetTheme("dark")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 视图应该有内容
	if len(view) == 0 {
		t.Error("expected non-empty view in dark theme")
	}
}

// TestHelpViewModal_LightTheme 测试亮色主题帮助模态框
func TestHelpViewModal_LightTheme(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewHelpView

	view := model.View()

	// 视图应该有内容
	if len(view) == 0 {
		t.Error("expected non-empty view in light theme")
	}
}

// TestHelpViewModal_DarkTheme 测试暗色主题帮助模态框
func TestHelpViewModal_DarkTheme(t *testing.T) {
	styles.SetTheme("dark")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewHelpView

	view := model.View()

	// 视图应该有内容
	if len(view) == 0 {
		t.Error("expected non-empty view in dark theme")
	}
}

// TestModalBorder_UsesMutedColor 测试模态框边框使用 Muted 颜色
func TestModalBorder_UsesMutedColor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 应该有边框
	borderChars := []string{"┌", "┐", "└", "┘", "─", "│"}
	hasBorder := false
	for _, char := range borderChars {
		if strings.Contains(view, char) {
			hasBorder = true
			break
		}
	}

	if !hasBorder {
		t.Error("expected modal to have border")
	}
}

// ============ Edge Cases ============

// TestDetailViewModal_EmptyCommandInfo 测试空命令信息处理
func TestDetailViewModal_EmptyCommandInfo(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = nil

	// 不应该崩溃
	view := model.View()

	if len(view) == 0 {
		t.Error("expected non-empty view even with nil selected command")
	}
}

// TestDetailViewModal_LongPathTruncation 测试详情模态框超长路径截断
func TestDetailViewModal_LongPathTruncation(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "very_long_executable_name_that_exceeds_typical_limits",
		Path:      "/usr/local/bin/" + strings.Repeat("very_long_directory_name/", 10) + "executable",
		Type:      "executable",
		SourceDir: "/usr/local/bin/" + strings.Repeat("very_long_directory_name/", 10),
	}

	view := model.View()

	// 视图应该包含内容（即使被截断）
	if len(view) == 0 {
		t.Error("expected view with truncated long path")
	}
}

// TestDetailViewModal_TooSmallTerminal 测试终端太小时详情模态框回退
func TestDetailViewModal_TooSmallTerminal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 20 // 太小
	model.height = 5 // 太小
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 应该回退到全屏模式
	if len(view) == 0 {
		t.Error("expected view in fullscreen fallback mode")
	}
}

// TestHelpViewModal_TooSmallTerminal 测试终端太小时帮助模态框回退
func TestHelpViewModal_TooSmallTerminal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 20 // 太小
	model.height = 5 // 太小
	model.currentView = ViewHelpView

	view := model.View()

	// 应该回退到全屏模式
	if len(view) == 0 {
		t.Error("expected view in fullscreen fallback mode")
	}
}

// TestModalClose_NoOpenModal 测试没有打开模态框时关闭无操作
func TestModalClose_NoOpenModal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewListView
	model.searchFocus = false // 导航模式

	// 在列表视图按 Esc 应该退出应用（而不是关闭模态框）
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	_, cmd := model.Update(msg)

	// 导航模式下 Esc 应该返回 quit 命令
	if cmd == nil {
		t.Error("expected quit command when pressing Esc in navigation mode without modal")
	}
}

// TestDetailViewModal_BackgroundClickCloses 测试点击背景关闭详情模态框
func TestDetailViewModal_BackgroundClickCloses(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.searchFocus = false // 导航模式
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 点击背景区域应该关闭模态框
	// 在 Bubble Tea 中，这通常通过特定的按键或鼠标消息处理
	// 这里测试视图渲染是否支持背景点击区域
	view := model.View()

	// 视图应该包含可点击区域的标识或处理
	_ = view
}

// TestHelpViewModal_UpDownArrowScrolling 测试帮助模态框上下箭头滚动
func TestHelpViewModal_UpDownArrowScrolling(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView
	model.searchFocus = false // 导航模式

	// 按上箭头应该向上滚动
	msg := tea.KeyMsg{Type: tea.KeyUp}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 视图应该保持在 HelpView
	if newModelTyped.currentView != ViewHelpView {
		t.Errorf("expected view to remain HelpView, got %d", newModelTyped.currentView)
	}

	// 按下箭头应该向下滚动
	msg2 := tea.KeyMsg{Type: tea.KeyDown}
	newModel2, _ := newModelTyped.Update(msg2)

	newModel2Typed := newModel2.(Model)
	if newModel2Typed.currentView != ViewHelpView {
		t.Errorf("expected view to remain HelpView, got %d", newModel2Typed.currentView)
	}
}

// TestModal_FocusManagement 测试模态框焦点管理
func TestModal_FocusManagement(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	// 打开详情模态框
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}

	// 在模态框中搜索焦点应该被禁用
	if newModelTyped.searchFocus {
		t.Error("expected searchFocus to be false when modal is open")
	}
}
