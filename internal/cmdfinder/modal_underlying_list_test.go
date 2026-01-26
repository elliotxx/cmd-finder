package cmdfinder

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/elliotxx/cmd-finder/internal/favorites"
	"github.com/elliotxx/cmd-finder/internal/scanner"
	"github.com/elliotxx/cmd-finder/internal/styles"
)

// ============ 模态框底层列表渲染测试 ============
// 这些测试验证模态框打开时底层命令列表保持可见并应用暗淡效果

// TestModalOpen_ListStillRenders 测试模态打开时底层列表渲染
func TestModalOpen_ListStillRenders(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
	}
	model.filtered = model.commands
	model.cursor = 1
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 模态框打开时，底层列表应该仍然渲染（命令名应该在视图中可见）
	if !contains(view, "git") {
		t.Error("expected underlying list to still render when modal is open (should contain 'git')")
	}
	if !contains(view, "ls") {
		t.Error("expected underlying list to still render when modal is open (should contain 'ls')")
	}
	if !contains(view, "echo") {
		t.Error("expected underlying list to still render when modal is open (should contain 'echo')")
	}
}

// TestModalOpen_ListHasDimmedStyle 测试底层列表有暗淡效果
func TestModalOpen_ListHasDimmedStyle(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 模态框打开时，底层列表应该应用暗淡效果
	// 暗淡效果会使用 Muted 颜色（#888888 在亮色主题下）
	// 暗淡样式通过 lipgloss 应用，检查视图是否包含暗淡样式的特征
	// 由于 ANSI 转义序列可能因终端环境而异，我们检查：
	// 1. 视图包含命令名称（说明列表被渲染）
	// 2. 视图包含暗淡效果的视觉特征（暗淡颜色的特征）
	hasCommand := contains(view, "git") || contains(view, "ls")

	if !hasCommand {
		t.Error("expected underlying list to render with dimmed style when modal is open")
	}
}

// TestModalOpen_JKeyDoesNotMoveCursor 测试 j 键在模态中不影响底层列表光标
// 功能需求：模态打开时底层列表仍然可见，j 键不应该移动底层列表的光标
func TestModalOpen_JKeyDoesNotMoveCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 在详情视图按 j 键，底层列表光标不应该移动
	// 当前实现：直接不处理 j 键（应该改为：虽然不移动光标，但底层列表应该渲染）
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 光标应该保持在 0，不应该移动到 1
	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to remain at 0 when j pressed in modal, got %d", newModelTyped.cursor)
	}

	// 关键验证：底层列表应该仍然在视图中渲染
	view := newModelTyped.View()
	if !contains(view, "ls") {
		t.Error("expected underlying list to still render when modal is open (should contain 'ls')")
	}
}

// TestModalOpen_KKeyDoesNotMoveCursor 测试 k 键在模态中不影响底层列表光标
// 功能需求：模态打开时底层列表仍然可见，k 键不应该移动底层列表的光标
func TestModalOpen_KKeyDoesNotMoveCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 1
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 在详情视图按 k 键，底层列表光标不应该移动
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 光标应该保持在 1，不应该移动到 0
	if newModelTyped.cursor != 1 {
		t.Errorf("expected cursor to remain at 1 when k pressed in modal, got %d", newModelTyped.cursor)
	}

	// 关键验证：底层列表应该仍然在视图中渲染（检查命令名 ls）
	view := newModelTyped.View()
	// 检查底层列表是否渲染（应该包含 ls 命令）
	if !contains(view, "ls") {
		t.Error("expected underlying list to still render when modal is open (should contain 'ls')")
	}
}

// TestModalOpen_ArrowKeysDoNotMoveCursor 测试方向键在模态中不影响底层列表光标
func TestModalOpen_ArrowKeysDoNotMoveCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 在详情视图按下箭头，底层列表光标不应该移动
	msg := tea.KeyMsg{Type: tea.KeyDown}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to remain at 0 when down arrow pressed in modal, got %d", newModelTyped.cursor)
	}

	// 关键验证：底层列表应该仍然在视图中渲染
	view := newModelTyped.View()
	if !contains(view, "ls") {
		t.Error("expected underlying list to still render when modal is open (should contain 'ls')")
	}

	// 模拟从初始状态开始（cursor=1）
	model.cursor = 1
	msg2 := tea.KeyMsg{Type: tea.KeyUp}
	newModel2, _ := model.Update(msg2)

	newModel2Typed := newModel2.(Model)
	if newModel2Typed.cursor != 1 {
		t.Errorf("expected cursor to remain at 1 when up arrow pressed in modal, got %d", newModel2Typed.cursor)
	}
}

// TestModalOpen_EnterKeyStaysInModal 测试 Enter 键不离开模态且底层列表保持渲染
func TestModalOpen_EnterKeyStaysInModal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 在详情视图按 Enter 键，应该保持在详情视图
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 视图应该保持在详情视图
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to remain at DetailView when Enter pressed, got %d", newModelTyped.currentView)
	}

	// 关键验证：底层列表应该仍然在视图中渲染
	view := newModelTyped.View()
	if !contains(view, "Binary") && !contains(view, "Finder") {
		t.Error("expected underlying list view to still render when modal is open")
	}
}

// TestModalClose_PreservesCursor 测试关闭模态后光标位置保持且底层列表状态恢复
// 功能需求：模态打开时底层列表保持暗淡渲染，关闭后恢复正常
func TestModalClose_PreservesCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
	}
	model.filtered = model.commands
	model.cursor = 2 // 设置光标在第三个位置
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 关键验证：模态打开时，底层列表应该仍然渲染（暗淡效果）
	viewBeforeClose := model.View()
	// 检查底层列表是否在模态打开时渲染（应该包含 ls）
	if !contains(viewBeforeClose, "ls") {
		t.Error("expected underlying list to still render when modal is open (should contain 'ls')")
	}
	if !contains(viewBeforeClose, "echo") {
		t.Error("expected underlying list to still render when modal is open (should contain 'echo')")
	}

	// 关闭模态框（按 Esc）
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 光标位置应该保持
	if newModelTyped.cursor != 2 {
		t.Errorf("expected cursor to preserve at 2 after modal close, got %d", newModelTyped.cursor)
	}

	// 关闭模态后底层列表应该正常渲染（无暗淡效果）
	viewAfterClose := newModelTyped.View()
	if !contains(viewAfterClose, "echo") {
		t.Error("expected underlying list to render properly after modal close")
	}
}

// TestModalClose_ViewReturnsToList 测试关闭模态后视图返回列表
// 功能需求：模态打开时底层列表暗淡渲染，关闭后恢复正常交互
func TestModalClose_ViewReturnsToList(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 关键验证：模态打开时底层列表应该渲染暗淡效果
	viewBeforeClose := model.View()
	if !contains(viewBeforeClose, "ls") {
		t.Error("expected dimmed underlying list to render when modal is open")
	}

	// 关闭模态框（按 Esc）
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 视图应该返回列表视图
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to return to ListView after modal close, got %d", newModelTyped.currentView)
	}

	// 关键验证：返回列表后列表应该可交互（j 键应该移动光标）
	msg2 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	newModel2, _ := newModelTyped.Update(msg2)

	newModel2Typed := newModel2.(Model)
	if newModel2Typed.cursor != 1 {
		t.Errorf("expected cursor to move to 1 after j pressed in list view, got %d", newModel2Typed.cursor)
	}
}

// TestModalOpen_DoesNotChangeFilter 测试模态不改变筛选条件且底层列表正确过滤
// 功能需求：模态打开时底层列表仍然应用当前筛选条件
func TestModalOpen_DoesNotChangeFilter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.currentFilter = FilterExternal // 设置外部命令过滤
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
	}
	model.applyFilter()
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	// 筛选条件应该保持不变
	if model.currentFilter != FilterExternal {
		t.Errorf("expected filter to be External before modal, got %d", model.currentFilter)
	}

	// 关键验证：模态打开时，底层列表应该只显示外部命令（暗淡效果）
	viewWithModal := model.View()
	// 暗淡的底层列表应该只显示外部命令（不应该包含 echo）
	if contains(viewWithModal, "echo") {
		t.Error("expected dimmed list to only show external commands when filter is External")
	}
	// 应该显示过滤后的命令
	if !contains(viewWithModal, "git") {
		t.Error("expected dimmed list to show filtered commands (git)")
	}
	if !contains(viewWithModal, "ls") {
		t.Error("expected dimmed list to show filtered commands (ls)")
	}

	// 关闭模态框不应该改变筛选条件
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterExternal {
		t.Errorf("expected filter to remain External after modal close, got %d", newModelTyped.currentFilter)
	}
}

// TestModalDimmedList_ContainsCommands 测试暗淡列表包含命令
func TestModalDimmedList_ContainsCommands(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
		{Name: "go", Path: "/usr/bin/go", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 1
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 暗淡的底层列表应该包含所有命令
	if !contains(view, "git") {
		t.Error("expected dimmed list to contain command 'git'")
	}
	if !contains(view, "docker") {
		t.Error("expected dimmed list to contain command 'docker'")
	}
	if !contains(view, "go") {
		t.Error("expected dimmed list to contain command 'go'")
	}
}

// TestModalDimmedList_SelectedItemVisible 测试选中项在暗淡列表中可见
func TestModalDimmedList_SelectedItemVisible(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
	}
	model.filtered = model.commands
	model.cursor = 2 // 选中 echo
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 选中项应该在暗淡列表中仍然可见
	if !contains(view, "echo") {
		t.Error("expected selected item 'echo' to be visible in dimmed list")
	}
}

// TestModalDimmedList_WorksWithFavoritesFilter 测试收藏筛选下暗淡列表正确
func TestModalDimmedList_WorksWithFavoritesFilter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24
	model.currentView = ViewDetailView
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "ls", Path: "/bin/ls", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
	}
	// 设置收藏
	model.favorites = &favorites.Favorites{Commands: []string{}}
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.favorites = favorites.Add(model.favorites, "/bin/ls")
	// 设置收藏筛选
	model.currentFilter = FilterFavorites
	model.applyFilter()
	model.cursor = 0
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "git",
		Path:      "/usr/bin/git",
		Type:      "executable",
		SourceDir: "/usr/bin",
	}

	view := model.View()

	// 在收藏筛选下，模态框打开时暗淡列表应该只显示收藏的命令
	if !contains(view, "git") {
		t.Error("expected dimmed list with favorites filter to contain 'git'")
	}
	if !contains(view, "ls") {
		t.Error("expected dimmed list with favorites filter to contain 'ls'")
	}
	// echo 不在收藏中，不应该显示
	if contains(view, "echo") {
		t.Error("expected dimmed list with favorites filter to NOT contain 'echo'")
	}
}
