package cmdfinder

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/table"
	"github.com/elliotxx/cmd-finder/internal/cache"
	"github.com/elliotxx/cmd-finder/internal/favorites"
	"github.com/elliotxx/cmd-finder/internal/recent"
	"github.com/elliotxx/cmd-finder/internal/scanner"
	"github.com/elliotxx/cmd-finder/internal/styles"
	"github.com/elliotxx/cmd-finder/internal/ui"
)

// setSearchInput 设置搜索框内容（用于测试）
func setSearchInput(m *Model, text string) {
	m.searchInput = ui.NewTextInput("")
	m.searchInput.SetValue(text)
}

// setSearchInputWithoutInit 直接设置搜索框内容（不重新初始化）
func setSearchInputWithoutInit(m *Model, text string) {
	m.searchInput.SetValue(text)
}

// 测试前设置临时缓存目录
func TestMain(m *testing.M) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "cmdfinder-test-*")
	if err != nil {
		fmt.Printf("创建临时目录失败: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// 设置测试缓存目录
	cache.SetTestCacheDir(tmpDir)

	// 运行测试
	code := m.Run()

	// 清理
	cache.ResetTestCacheDir()

	os.Exit(code)
}

// TestNewModel_InitialState 测试新模型的初始状态
func TestNewModel_InitialState(t *testing.T) {
	model := NewModel()

	if model.width != 80 {
		t.Errorf("expected initial width 80, got %d", model.width)
	}

	if model.height != 24 {
		t.Errorf("expected initial height 24, got %d", model.height)
	}

	if model.currentView != ViewListView {
		t.Errorf("expected initial view to be ListView, got %d", model.currentView)
	}

	if model.currentFilter != FilterAll {
		t.Errorf("expected initial filter to be All, got %d", model.currentFilter)
	}

	if model.cursor != 0 {
		t.Errorf("expected initial cursor 0, got %d", model.cursor)
	}

	if model.scroll != 0 {
		t.Errorf("expected initial scroll 0, got %d", model.scroll)
	}

	if model.searchInput.Value() != "" {
		t.Errorf("expected empty search input, got '%s'", model.searchInput.Value())
	}

	if len(model.commands) != 0 {
		t.Errorf("expected empty commands, got %d", len(model.commands))
	}

	if len(model.filtered) != 0 {
		t.Errorf("expected empty filtered, got %d", len(model.filtered))
	}
}

// TestNewModel_SearchFocusIsTrueByDefault 测试新模型默认搜索聚焦
func TestNewModel_SearchFocusIsTrueByDefault(t *testing.T) {
	model := NewModel()

	if !model.searchFocus {
		t.Error("expected search focus to be true by default")
	}
}

// TestInit_ReturnsBatchCmd 测试 Init 返回批量命令
func TestInit_ReturnsBatchCmd(t *testing.T) {
	model := NewModel()

	cmd := model.Init()
	if cmd == nil {
		t.Fatal("expected non-nil command from Init()")
	}
}

// TestUpdate_TickMessage_IncrementsFrame 测试 Tick 消息递增帧数
func TestUpdate_TickMessage_IncrementsFrame(t *testing.T) {
	model := NewModel()
	initialFrame := model.scanningFrame

	msg := TickMsg(time.Now())
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.scanningFrame <= initialFrame {
		t.Errorf("expected frame to increment, was %d, now %d", initialFrame, newModelTyped.scanningFrame)
	}
}

// TestUpdate_WindowSizeMsg_UpdatesDimensions 测试窗口大小消息更新尺寸
func TestUpdate_WindowSizeMsg_UpdatesDimensions(t *testing.T) {
	model := NewModel()

	msg := tea.WindowSizeMsg{Width: 100, Height: 50}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.width != 100 {
		t.Errorf("expected width 100, got %d", newModelTyped.width)
	}

	if newModelTyped.height != 50 {
		t.Errorf("expected height 50, got %d", newModelTyped.height)
	}
}

// TestUpdate_KeyMsg_CtrlC_ReturnsQuitCmd 测试 Ctrl+C 返回退出命令
func TestUpdate_KeyMsg_CtrlC_ReturnsQuitCmd(t *testing.T) {
	model := NewModel()

	msg := tea.KeyMsg{Type: tea.KeyCtrlC}
	newModel, cmd := model.Update(msg)

	if cmd == nil {
		t.Fatal("expected non-nil quit command")
	}

	if newModel == nil {
		t.Fatal("expected non-nil model")
	}
}

// TestUpdate_KeyMsg_q_ReturnsQuitCmd 测试 q 键返回退出命令
func TestUpdate_KeyMsg_q_ReturnsQuitCmd(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 q 键才退出应用（搜索模式下 q 会被添加到搜索框）
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	newModel, cmd := model.Update(msg)

	if cmd == nil {
		t.Fatal("expected non-nil quit command")
	}

	if newModel == nil {
		t.Fatal("expected non-nil model")
	}
}

// TestUpdate_KeyMsg_j_IncrementsCursor 测试 j 键递增光标
func TestUpdate_KeyMsg_j_IncrementsCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 j 键才移动光标（搜索模式下 j 会被添加到搜索框）
	model.searchFocus = false
	// 添加一些命令
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.filtered = model.commands

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 1 {
		t.Errorf("expected cursor to be 1, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_k_DecrementsCursor 测试 k 键递减光标
func TestUpdate_KeyMsg_k_DecrementsCursor(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 1 // 设置初始光标位置

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to be 0, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_Slash_SetsSearchFocus 测试 / 键设置搜索焦点
func TestUpdate_KeyMsg_Slash_SetsSearchFocus(t *testing.T) {
	model := NewModel()

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if !newModelTyped.searchFocus {
		t.Error("expected search focus to be true")
	}
}

// TestUpdate_KeyMsg_r_SetsScanningFlag 测试 r 键设置扫描标志
func TestUpdate_KeyMsg_r_SetsScanningFlag(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 r 键才触发刷新（搜索模式下 r 会被添加到搜索框）
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if !newModelTyped.scanning {
		t.Error("expected scanning flag to be true")
	}
}

// TestUpdate_KeyMsg_Question_SwitchesToHelpView 测试 ? 键切换到帮助视图
func TestUpdate_KeyMsg_Question_SwitchesToHelpView(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 ? 键才显示帮助（搜索模式下 ? 会被添加到搜索框）
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewHelpView {
		t.Errorf("expected view to be HelpView, got %d", newModelTyped.currentView)
	}
}

// TestUpdate_KeyMsg_1_SetsFilterToAll 测试 1 键设置过滤器为全部
func TestUpdate_KeyMsg_1_SetsFilterToAll(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 1 键才切换过滤（搜索模式下 1 会被添加到搜索框）
	model.searchFocus = false
	model.currentFilter = FilterBuiltin

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterAll {
		t.Errorf("expected filter to be All, got %d", newModelTyped.currentFilter)
	}

	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to reset to 0, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_2_SetsFilterToExternal 测试 2 键设置过滤器为外部
func TestUpdate_KeyMsg_2_SetsFilterToExternal(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 2 键才切换过滤（搜索模式下 2 会被添加到搜索框）
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterExternal {
		t.Errorf("expected filter to be External, got %d", newModelTyped.currentFilter)
	}
}

// TestUpdate_KeyMsg_3_SetsFilterToBuiltin 测试 3 键设置过滤器为内置
func TestUpdate_KeyMsg_3_SetsFilterToBuiltin(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 3 键才切换过滤（搜索模式下 3 会被添加到搜索框）
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterBuiltin {
		t.Errorf("expected filter to be Builtin, got %d", newModelTyped.currentFilter)
	}
}

// TestApplyFilter_EmptyCommands_NoPanic 测试空命令列表过滤不崩溃
func TestApplyFilter_EmptyCommands_NoPanic(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{}
	model.applyFilter()

	if len(model.filtered) != 0 {
		t.Errorf("expected empty filtered list, got %d", len(model.filtered))
	}
}

// TestApplyFilter_WithSearchInput_FiltersCorrectly 测试搜索输入过滤正确
func TestApplyFilter_WithSearchInput_FiltersCorrectly(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "example", Path: "/bin/example", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")
	model.applyFilter()

	if len(model.filtered) != 2 {
		t.Errorf("expected 2 filtered commands, got %d", len(model.filtered))
	}

	for _, cmd := range model.filtered {
		if cmd.Name != "test1" && cmd.Name != "test2" {
			t.Errorf("unexpected command in filtered list: %s", cmd.Name)
		}
	}
}

// TestApplyFilter_WithExternalFilter_FiltersCorrectly 测试外部过滤器正确过滤
func TestApplyFilter_WithExternalFilter_FiltersCorrectly(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.currentFilter = FilterExternal
	model.applyFilter()

	if len(model.filtered) != 2 {
		t.Errorf("expected 2 filtered commands, got %d", len(model.filtered))
	}

	for _, cmd := range model.filtered {
		if cmd.Type == "builtin" {
			t.Errorf("unexpected builtin command in filtered list: %s", cmd.Name)
		}
	}
}

// TestApplyFilter_WithBuiltinFilter_FiltersCorrectly 测试内置过滤器正确过滤
func TestApplyFilter_WithBuiltinFilter_FiltersCorrectly(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "echo", Path: "(builtin)", Type: "builtin"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.currentFilter = FilterBuiltin
	model.applyFilter()

	if len(model.filtered) != 1 {
		t.Errorf("expected 1 filtered command, got %d", len(model.filtered))
	}

	if model.filtered[0].Type != "builtin" {
		t.Errorf("expected builtin command, got %s", model.filtered[0].Type)
	}
}

// TestMoveCursor_BeyondBounds_ClampsCorrectly 测试光标移动超出边界时正确限制
func TestMoveCursor_BeyondBounds_ClampsCorrectly(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	model.filtered = model.commands
	model.height = 10 // 设置窗口高度

	// 向上移动（应该保持在 0）
	model.moveCursor(-1)
	if model.cursor != 0 {
		t.Errorf("expected cursor to remain at 0, got %d", model.cursor)
	}

	// 向下移动 - 但由于只有1个元素，cursor 保持在 0
	model.moveCursor(1)
	// moveCursor 先增加，然后检查边界并限制到 len-1 = 0
	if model.cursor != 0 {
		t.Errorf("expected cursor to remain at 0 (clamped), got %d", model.cursor)
	}

	// 尝试移动超出范围
	model.moveCursor(10)
	// 由于只有1个元素，cursor 会被限制在 0
	if model.cursor != 0 {
		t.Errorf("expected cursor to be clamped, got %d", model.cursor)
	}
}

// TestView_ReturnsNonEmptyString 测试 View 返回非空字符串
func TestView_ReturnsNonEmptyString(t *testing.T) {
	model := NewModel()

	view := model.View()
	if view == "" {
		t.Error("expected non-empty view output")
	}
}

// TestView_DetailViewWithNilSelectedCmd_HandlesGracefully 测试详情视图处理 nil 选中命令
func TestView_DetailViewWithNilSelectedCmd_HandlesGracefully(t *testing.T) {
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = nil

	// 应该不崩溃，返回错误消息
	view := model.View()
	if view == "" {
		t.Error("expected non-empty view output even with nil selected command")
	}
}

// TestRenderListView_EmptyCommands_DisplaysMessage 测试渲染空命令列表显示消息
func TestRenderListView_EmptyCommands_DisplaysMessage(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{}
	model.filtered = model.commands

	view := model.renderListView()
	if view == "" {
		t.Error("expected non-empty view output")
	}

	// 应该包含"没有找到"或类似的文本
}

// TestSetStatus_UpdatesStatusMessage 测试设置状态消息
func TestSetStatus_UpdatesStatusMessage(t *testing.T) {
	model := NewModel()

	testMsg := "Test message"
	model.setStatus(testMsg)

	if model.statusMsg != testMsg {
		t.Errorf("expected status message '%s', got '%s'", testMsg, model.statusMsg)
	}

	if model.statusTime.IsZero() {
		t.Error("expected status time to be set")
	}
}

// TestScanCompleteMsg_LoadsCommands 测试扫描完成消息加载命令
func TestScanCompleteMsg_LoadsCommands(t *testing.T) {
	model := NewModel()

	commands := []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	builtins := []string{"echo", "cd"}

	msg := ScanCompleteMsg{
		Commands: commands,
		Builtins: builtins,
	}

	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	// 应该包含外部命令和内置命令
	expectedMinLen := len(commands) + len(builtins)
	if len(newModelTyped.commands) < expectedMinLen {
		t.Errorf("expected at least %d commands, got %d", expectedMinLen, len(newModelTyped.commands))
	}

	if newModelTyped.scanning {
		t.Error("expected scanning flag to be false after scan complete")
	}
}

// TestCacheLoadedMsg_LoadsFromCache 测试缓存加载消息从缓存加载
func TestCacheLoadedMsg_LoadsFromCache(t *testing.T) {
	model := NewModel()

	commands := []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	builtins := []string{"echo"}
	cacheTime := time.Now()

	msg := CacheLoadedMsg{
		Commands:  commands,
		Builtins:  builtins,
		ScannedAt: cacheTime,
	}

	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	if len(newModelTyped.commands) == 0 {
		t.Error("expected commands to be loaded from cache")
	}

	if newModelTyped.cacheTime.IsZero() {
		t.Error("expected cache time to be set")
	}
}

// TestStyles_ConstantsAreDefined 测试样式常量已定义
func TestStyles_ConstantsAreDefined(t *testing.T) {
	// 验证颜色常量
	if styles.PrimaryColor == "" {
		t.Error("expected PrimaryColor to be defined")
	}

	if styles.SecondaryColor == "" {
		t.Error("expected SecondaryColor to be defined")
	}

	if styles.AccentColor == "" {
		t.Error("expected AccentColor to be defined")
	}

	// 验证样式
	if styles.Title.Render("") == "" {
		t.Error("expected Title style to be defined")
	}

	if styles.SelectedItem.Render("") == "" {
		t.Error("expected SelectedItem style to be defined")
	}

	if styles.SearchBox.Render("") == "" {
		t.Error("expected SearchBox style to be defined")
	}

	// 验证图标
	if styles.Icons.External == "" {
		t.Error("expected External icon to be defined")
	}

	if styles.Icons.Builtin == "" {
		t.Error("expected Builtin icon to be defined")
	}

	if styles.Icons.Symlink == "" {
		t.Error("expected Symlink icon to be defined")
	}
}

// TestMoveCursor_AutoScroll 测试自动滚动
func TestMoveCursor_AutoScroll(t *testing.T) {
	model := NewModel()

	// 创建多个命令
	for i := 0; i < 20; i++ {
		model.commands = append(model.commands, scanner.CommandInfo{
			Name: fmt.Sprintf("test%d", i),
			Path: fmt.Sprintf("/bin/test%d", i),
			Type: "executable",
		})
	}
	model.filtered = model.commands
	model.height = 10 // 窗口高度 10
	visibleHeight := model.height - 8

	// 移动到超过可见区域
	for i := 0; i < visibleHeight+2; i++ {
		model.moveCursor(1)
	}

	// 验证滚动位置正确 - scroll 应该保持为 0，因为可见高度足够
	if model.scroll != 0 {
		t.Errorf("expected scroll to be 0, got scroll=%d, cursor=%d", model.scroll, model.cursor)
	}
}

// TestThemeMode_String 测试主题模式字符串表示
func TestThemeMode_String(t *testing.T) {
	if ThemeLight.String() != "light" {
		t.Errorf("expected 'light', got '%s'", ThemeLight.String())
	}

	if ThemeDark.String() != "dark" {
		t.Errorf("expected 'dark', got '%s'", ThemeDark.String())
	}
}

// TestThemeMode_SetFromString 测试从字符串设置主题模式
func TestThemeMode_SetFromString(t *testing.T) {
	var mode ThemeMode

	mode.SetFromString("dark")
	if mode != ThemeDark {
		t.Errorf("expected ThemeDark, got %v", mode)
	}

	mode.SetFromString("light")
	if mode != ThemeLight {
		t.Errorf("expected ThemeLight, got %v", mode)
	}

	mode.SetFromString("invalid")
	if mode != ThemeLight {
		t.Errorf("expected default ThemeLight for invalid input, got %v", mode)
	}
}

// TestUpdate_KeyMsg_CtrlT_TogglesTheme 测试 Ctrl+T 切换主题
func TestUpdate_KeyMsg_CtrlT_TogglesTheme(t *testing.T) {
	// 保存并设置测试环境变量
	originalColorFgbg := os.Getenv("COLORFGBG")
	originalTermProgram := os.Getenv("TERM_PROGRAM")
	defer func() {
		os.Setenv("COLORFGBG", originalColorFgbg)
		os.Setenv("TERM_PROGRAM", originalTermProgram)
	}()

	// 设置 COLORFGBG 模拟亮色终端，确保初始主题是亮色
	os.Setenv("COLORFGBG", "0;15")
	os.Setenv("TERM_PROGRAM", "")

	// 创建一个带有亮色主题配置的缓存
	tmpDir, err := os.MkdirTemp("", "cmdfinder-theme-test-*")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cache.SetTestCacheDir(tmpDir)
	defer cache.ResetTestCacheDir()

	// 创建缓存并保存亮色主题
	c, err := cache.NewCache()
	if err != nil {
		t.Fatalf("创建缓存失败: %v", err)
	}
	// 保存亮色主题配置
	c.SaveTheme("light")

	// 重置样式为亮色，确保测试从已知状态开始
	styles.SetTheme("light")

	// 重新创建模型，这次会读取缓存中的亮色主题配置
	model := NewModel()

	// 验证初始是亮色主题
	if model.themeMode != ThemeLight {
		t.Errorf("expected initial theme to be ThemeLight, got %v", model.themeMode)
	}

	// 发送 Ctrl+T 消息
	msg := tea.KeyMsg{Type: tea.KeyCtrlT}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	// 切换后应该是暗色主题
	if newModelTyped.themeMode != ThemeDark {
		t.Errorf("expected theme to be ThemeDark after toggle, got %v", newModelTyped.themeMode)
	}

	// 验证 styles 主题也切换了
	currentTheme := styles.GetCurrentTheme()
	if currentTheme.Name != "dark" {
		t.Errorf("expected styles theme to be 'dark', got '%s'", currentTheme.Name)
	}

	// 再次切换
	newModel2, _ := newModelTyped.Update(msg)
	newModel2Typed := newModel2.(Model)

	if newModel2Typed.themeMode != ThemeLight {
		t.Errorf("expected theme to be ThemeLight after second toggle, got %v", newModel2Typed.themeMode)
	}
}

// TestUpdate_KeyMsg_Down_MovesCursor 测试 ↓ 键移动光标
func TestUpdate_KeyMsg_Down_MovesCursor(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.filtered = model.commands

	msg := tea.KeyMsg{Type: tea.KeyDown}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 1 {
		t.Errorf("expected cursor to be 1, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_Up_MovesCursor 测试 ↑ 键移动光标
func TestUpdate_KeyMsg_Up_MovesCursor(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 1

	msg := tea.KeyMsg{Type: tea.KeyUp}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to be 0, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_Enter_ShowsDetail 测试 Enter 键显示详情
func TestUpdate_KeyMsg_Enter_ShowsDetail(t *testing.T) {
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}

	if newModelTyped.selectedCmd == nil {
		t.Error("expected selectedCmd to be set")
	}
}

// TestUpdate_KeyMsg_Esc_ReturnsToList 测试 Esc 键返回列表
func TestUpdate_KeyMsg_Esc_ReturnsToList(t *testing.T) {
	model := NewModel()
	model.currentView = ViewDetailView

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}
}

// TestUpdate_KeyMsg_l_ShowsDetail 测试 l 键显示详情
func TestUpdate_KeyMsg_l_ShowsDetail(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 导航模式下 l 键才显示详情（搜索模式下 l 会被添加到搜索框）
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	model.filtered = model.commands

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}
}

// TestUpdate_KeyMsg_Backspace_DeletesChar 测试 Backspace 删除字符
func TestUpdate_KeyMsg_Backspace_DeletesChar(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = true
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.searchInput.Value() != "tes" {
		t.Errorf("expected searchInput to be 'tes', got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestUpdate_KeyMsg_Backspace_DoesNothingWhenEmpty 测试空输入时 Backspace 不操作
func TestUpdate_KeyMsg_Backspace_DoesNothingWhenEmpty(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = true
	model.searchInput = ui.NewTextInput("")

	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.searchInput.Value() != "" {
		t.Errorf("expected empty searchInput, got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestUpdate_KeyMsg_Backspace_OnlyInSearchMode 测试非搜索模式下 Backspace 不生效
func TestUpdate_KeyMsg_Backspace_OnlyInSearchMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 非搜索模式下，Backspace 不应该删除字符
	if newModelTyped.searchInput.Value() != "test" {
		t.Errorf("expected searchInput to remain 'test', got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestView_ContainsThemeToggleHint 测试视图包含主题切换提示
func TestView_ContainsThemeToggleHint(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	view := model.View()
	if !contains(view, "Ctrl+T") {
		t.Error("expected view to contain 'Ctrl+T' hint")
	}

	if !contains(view, "主题") {
		t.Error("expected view to contain '主题' text")
	}
}

// TestHelpView_ContainsThemeToggle 测试帮助视图包含主题切换说明
func TestHelpView_ContainsThemeToggle(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.renderHelpView()
	if !contains(view, "Ctrl+T") {
		t.Error("expected help view to contain 'Ctrl+T'")
	}
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestUpdate_KeyMsg_Esc_ExitsSearchMode 测试 ESC 键退出搜索模式（不退出应用）
func TestUpdate_KeyMsg_Esc_ExitsSearchMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = true
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.searchFocus {
		t.Error("expected search focus to be false after ESC")
	}

	// ESC 退出搜索模式后应该保持在列表视图，不退出应用
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to remain ListView, got %d", newModelTyped.currentView)
	}

	// ESC 不应该清除搜索框内容
	if newModelTyped.searchInput.Value() != "test" {
		t.Errorf("expected searchInput to remain 'test', got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestUpdate_KeyMsg_Esc_InNavMode_QuitsApp 测试 ESC 在导航模式下退出应用
func TestUpdate_KeyMsg_Esc_InNavMode_QuitsApp(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, cmd := model.Update(msg)

	// 导航模式下 ESC 应该返回退出命令
	if cmd == nil {
		t.Error("expected quit command in navigation mode")
	}

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to remain ListView, got %d", newModelTyped.currentView)
	}
}

// TestUpdate_KeyMsg_Slash_ReentersSearch 测试 / 键重新进入搜索模式
func TestUpdate_KeyMsg_Slash_ReentersSearch(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if !newModelTyped.searchFocus {
		t.Error("expected search focus to be true after /")
	}

	// 重新进入搜索后，搜索框内容应该保留
	if newModelTyped.searchInput.Value() != "test" {
		t.Errorf("expected searchInput to remain 'test', got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestUpdate_KeyMsg_Tab_CyclesFilter 测试 Tab 键循环切换过滤器
func TestUpdate_KeyMsg_Tab_CyclesFilter(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 初始状态应该是 FilterAll
	if model.currentFilter != FilterAll {
		t.Errorf("expected initial filter to be FilterAll, got %d", model.currentFilter)
	}

	msg := tea.KeyMsg{Type: tea.KeyTab}

	// Tab: All -> External
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterExternal {
		t.Errorf("expected filter to be External after first Tab, got %d", newModelTyped.currentFilter)
	}

	// Tab: External -> Builtin
	newModel2, _ := newModelTyped.Update(msg)
	newModel2Typed := newModel2.(Model)
	if newModel2Typed.currentFilter != FilterBuiltin {
		t.Errorf("expected filter to be Builtin after second Tab, got %d", newModel2Typed.currentFilter)
	}

	// Tab: Builtin -> Favorites (现在有5个过滤器)
	newModel3, _ := newModel2Typed.Update(msg)
	newModel3Typed := newModel3.(Model)
	if newModel3Typed.currentFilter != FilterFavorites {
		t.Errorf("expected filter to be Favorites after third Tab, got %d", newModel3Typed.currentFilter)
	}

	// Tab: Favorites -> Recent
	newModel4, _ := newModel3Typed.Update(msg)
	newModel4Typed := newModel4.(Model)
	if newModel4Typed.currentFilter != FilterRecent {
		t.Errorf("expected filter to be Recent after fourth Tab, got %d", newModel4Typed.currentFilter)
	}

	// Tab: Recent -> All (循环回起点)
	newModel5, _ := newModel4Typed.Update(msg)
	newModel5Typed := newModel5.(Model)
	if newModel5Typed.currentFilter != FilterAll {
		t.Errorf("expected filter to be All after fifth Tab (cycle back), got %d", newModel5Typed.currentFilter)
	}
}

// TestUpdate_KeyMsg_Tab_ResetsCursor 测试 Tab 切换时重置光标
func TestUpdate_KeyMsg_Tab_ResetsCursor(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 1 // 设置光标位置

	msg := tea.KeyMsg{Type: tea.KeyTab}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// Tab 切换后光标应该重置为 0
	if newModelTyped.cursor != 0 {
		t.Errorf("expected cursor to reset to 0 after Tab, got %d", newModelTyped.cursor)
	}
}

// TestHelpView_ContainsNewShortcuts 测试帮助视图包含新的快捷键说明
func TestHelpView_ContainsNewShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.renderHelpView()

	// 检查 Tab 说明
	if !contains(view, "Tab") && !contains(view, "切换标签") {
		t.Error("expected help view to contain Tab/switch tab hint")
	}

	// 检查 1/2/3 备用键说明
	if !contains(view, "1") || !contains(view, "2") || !contains(view, "3") {
		t.Error("expected help view to contain 1/2/3 filter shortcuts")
	}
}

// TestView_SearchFocusedShowsActiveStyle 测试搜索聚焦时显示活动样式
func TestView_SearchFocusedShowsActiveStyle(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 默认 searchFocus = true
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	model.filtered = model.commands

	view := model.renderListView()
	if !contains(view, "test") {
		t.Error("expected view to contain search input")
	}
}

// US-001: Vim 模式下 j/k 上下移动

// TestUpdate_KeyMsg_j_InNavMode_MovesCursorDown 测试 vim 模式下 j 键向下移动
func TestUpdate_KeyMsg_j_InNavMode_MovesCursorDown(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// vim 模式 (searchFocus = false)
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
		{Name: "test3", Path: "/bin/test3", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 1 {
		t.Errorf("expected cursor to be 1, got %d", newModelTyped.cursor)
	}
}

// TestUpdate_KeyMsg_k_InNavMode_MovesCursorUp 测试 vim 模式下 k 键向上移动
func TestUpdate_KeyMsg_k_InNavMode_MovesCursorUp(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// vim 模式 (searchFocus = false)
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
		{Name: "test2", Path: "/bin/test2", Type: "executable"},
		{Name: "test3", Path: "/bin/test3", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 2

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.cursor != 1 {
		t.Errorf("expected cursor to be 1, got %d", newModelTyped.cursor)
	}
}

// US-002: Vim 模式下 l 进入详情页

// TestUpdate_KeyMsg_l_InNavMode_ShowsDetail 测试 vim 模式下 l 键进入详情页
func TestUpdate_KeyMsg_l_InNavMode_ShowsDetail(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// vim 模式 (searchFocus = false)
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "test1", Path: "/bin/test1", Type: "executable"},
	}
	model.filtered = model.commands
	model.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to be DetailView, got %d", newModelTyped.currentView)
	}

	if newModelTyped.selectedCmd == nil {
		t.Error("expected selectedCmd to be set")
	}
}

// US-003: Vim 模式下 i 聚焦搜索框

// TestUpdate_KeyMsg_i_InNavMode_FocusesSearch 测试 vim 模式下 i 键聚焦搜索框
func TestUpdate_KeyMsg_i_InNavMode_FocusesSearch(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// vim 模式 (searchFocus = false)
	model.searchFocus = false
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	if !newModelTyped.searchFocus {
		t.Error("expected searchFocus to be true after i")
	}

	// 搜索框内容应该保留
	if newModelTyped.searchInput.Value() != "test" {
		t.Errorf("expected searchInput to remain 'test', got '%s'", newModelTyped.searchInput.Value())
	}
}

// TestUpdate_KeyMsg_EscInSearch_ReturnsToNavMode 测试搜索框按 ESC 返回 vim 模式
func TestUpdate_KeyMsg_EscInSearch_ReturnsToNavMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 搜索聚焦模式
	model.searchFocus = true
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("test")

	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 应该返回 vim 模式（不退出应用）
	if newModelTyped.searchFocus {
		t.Error("expected searchFocus to be false after ESC")
	}

	// 应该保持在列表视图
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to remain ListView, got %d", newModelTyped.currentView)
	}

	// ESC 不应该清除搜索框内容
	if newModelTyped.searchInput.Value() != "test" {
		t.Errorf("expected searchInput to remain 'test', got '%s'", newModelTyped.searchInput.Value())
	}
}

// US-004: Vim 模式下 q 退出应用

// TestUpdate_KeyMsg_q_InNavMode_QuitsApp 测试 vim 模式下 q 键退出应用
func TestUpdate_KeyMsg_q_InNavMode_QuitsApp(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// vim 模式 (searchFocus = false)
	model.searchFocus = false

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	newModel, cmd := model.Update(msg)

	// 应该返回 quit 命令
	if cmd == nil {
		t.Error("expected quit command when pressing q in nav mode")
	}

	newModelTyped := newModel.(Model)
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to remain ListView, got %d", newModelTyped.currentView)
	}
}

// US-005: 详情页 h 返回列表

// TestUpdate_KeyMsg_h_InDetailView_ReturnsToList 测试详情页 h 键返回列表
func TestUpdate_KeyMsg_h_InDetailView_ReturnsToList(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.searchFocus = false // vim 模式

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}}
	newModel, _ := model.Update(msg)

	newModelTyped := newModel.(Model)
	// 应该返回列表视图
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected view to be ListView, got %d", newModelTyped.currentView)
	}

	// 应该保持 vim 模式（searchFocus = false）
	if newModelTyped.searchFocus {
		t.Error("expected searchFocus to remain false after h")
	}
}

// US-006: 详情页 Enter 复制路径

// TestUpdate_KeyMsg_EnterInDetailView_CopiesPath 测试详情页 Enter 复制路径
func TestUpdate_KeyMsg_EnterInDetailView_CopiesPath(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewDetailView
	model.selectedCmd = &scanner.CommandInfo{
		Name:      "ls",
		Path:      "/bin/ls",
		Type:      "executable",
		SourceDir: "/bin",
	}

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, cmd := model.Update(msg)

	// 应该返回命令（用于执行复制操作）
	if cmd == nil {
		t.Error("expected non-nil command when pressing Enter in detail view")
	}

	newModelTyped := newModel.(Model)
	// 视图应该保持在详情页
	if newModelTyped.currentView != ViewDetailView {
		t.Errorf("expected view to remain DetailView, got %d", newModelTyped.currentView)
	}
}

// TestCopyToClipboard_CopiesPath 测试剪贴板复制函数
func TestCopyToClipboard_CopiesPath(t *testing.T) {
	testPath := "/bin/ls"
	err := copyToClipboard(testPath)
	// macOS 上应该成功，其他系统跳过
	if runtime.GOOS == "darwin" {
		if err != nil {
			t.Errorf("expected no error on darwin, got %v", err)
		}
	}
}

// US-007: 更新帮助文档

// TestHelpView_ContainsVimShortcuts 测试帮助视图包含 vim 快捷键说明
func TestHelpView_ContainsVimShortcuts(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.renderHelpView()

	// 检查 h 说明
	if !contains(view, "h") {
		t.Error("expected help view to contain 'h'")
	}

	// 检查 i 说明
	if !contains(view, "i") {
		t.Error("expected help view to contain 'i'")
	}

	// 检查 q 说明
	if !contains(view, "q") {
		t.Error("expected help view to contain 'q'")
	}
}

// TestSearchMode_InitialIsExact 测试初始搜索模式是精确模式
func TestSearchMode_InitialIsExact(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	if model.searchMode != SearchExact {
		t.Errorf("expected initial search mode to be SearchExact, got %d", model.searchMode)
	}
}

// TestSearchMode_Toggle 测试 Ctrl+F 切换搜索模式
func TestSearchMode_Toggle(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 初始应该是精确模式
	if model.searchMode != SearchExact {
		t.Errorf("expected SearchExact, got %d", model.searchMode)
	}

	// 切换到模糊模式
	msg := tea.KeyMsg{Type: tea.KeyCtrlF}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	if newModelTyped.searchMode != SearchFuzzy {
		t.Errorf("expected SearchFuzzy after Ctrl+F, got %d", newModelTyped.searchMode)
	}

	// 再次切换回精确模式
	msg2 := tea.KeyMsg{Type: tea.KeyCtrlF}
	newModel2, _ := newModelTyped.Update(msg2)
	newModel2Typed := newModel2.(Model)

	if newModel2Typed.searchMode != SearchExact {
		t.Errorf("expected SearchExact after second Ctrl+F, got %d", newModel2Typed.searchMode)
	}
}

// TestSearchMode_String 测试搜索模式字符串表示
func TestSearchMode_String(t *testing.T) {
	if SearchExact.String() != "精确" {
		t.Errorf("expected '精确', got '%s'", SearchExact.String())
	}

	if SearchFuzzy.String() != "模糊" {
		t.Errorf("expected '模糊', got '%s'", SearchFuzzy.String())
	}
}

// TestStatusBar_ShowsSearchMode 测试状态栏显示搜索模式
func TestStatusBar_ShowsSearchMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 100

	// 初始状态应该显示精确模式
	statusBar := model.renderStatusBar()
	if !contains(statusBar, "精确模式") {
		t.Error("expected status bar to contain '精确模式'")
	}

	// 切换到模糊模式后应该显示模糊模式
	msg := tea.KeyMsg{Type: tea.KeyCtrlF}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	statusBar2 := newModelTyped.renderStatusBar()
	if !contains(statusBar2, "模糊模式") {
		t.Error("expected status bar to contain '模糊模式' after Ctrl+F")
	}
}

// TestStatusBar_ShowsFuzzyMatchCount 测试模糊搜索时显示匹配数量
func TestStatusBar_ShowsFuzzyMatchCount(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 100
	model.searchMode = SearchFuzzy
	model.searchInput = ui.NewTextInput("")
	model.searchInput.SetValue("go")

	// 触发过滤
	model.applyFilter()

	statusBar := model.renderStatusBar()
	if !contains(statusBar, "模糊") {
		t.Error("expected status bar to contain '模糊' in fuzzy mode")
	}

	if !contains(statusBar, "匹配:") {
		t.Error("expected status bar to contain '匹配:'")
	}
}

// TestFavorites_AddCommand 测试收藏命令
func TestFavorites_AddCommand(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 清空收藏确保测试隔离
	model.favorites = &favorites.Favorites{Commands: []string{}}

	if model.favorites == nil {
		t.Fatal("expected favorites to be initialized")
	}

	// 添加命令到收藏
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")

	if !favorites.Contains(model.favorites, "/usr/bin/git") {
		t.Error("expected git to be in favorites")
	}

	if favorites.Len(model.favorites) != 1 {
		t.Errorf("expected 1 favorite, got %d", favorites.Len(model.favorites))
	}
}

// TestFavorites_RemoveCommand 测试取消收藏
func TestFavorites_RemoveCommand(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 清空收藏确保测试隔离
	model.favorites = &favorites.Favorites{Commands: []string{}}

	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.favorites = favorites.Add(model.favorites, "/usr/bin/docker")

	if !favorites.Contains(model.favorites, "/usr/bin/git") {
		t.Error("expected git to be in favorites")
	}

	// 取消收藏 git
	model.favorites = favorites.Remove(model.favorites, "/usr/bin/git")

	if favorites.Contains(model.favorites, "/usr/bin/git") {
		t.Error("expected git to be removed from favorites")
	}

	if favorites.Len(model.favorites) != 1 {
		t.Errorf("expected 1 favorite, got %d", favorites.Len(model.favorites))
	}
}

// TestToggleFavorite_Adds 测试收藏当前选中命令
func TestToggleFavorite_Adds(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
	}
	model.applyFilter()

	if model.cursor >= len(model.filtered) {
		t.Fatal("no command selected")
	}

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})

	typedModel := newModel.(Model)
	if !favorites.Contains(typedModel.favorites, "/usr/bin/git") {
		t.Error("expected git to be in favorites after pressing m")
	}
}

// TestToggleFavorite_Removes 测试取消收藏当前选中命令
func TestToggleFavorite_Removes(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false // 导航模式
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.applyFilter()

	// 确认已收藏
	if !favorites.Contains(model.favorites, "/usr/bin/git") {
		t.Error("expected git to be in favorites before toggle")
	}

	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})

	typedModel := newModel.(Model)
	if favorites.Contains(typedModel.favorites, "/usr/bin/git") {
		t.Error("expected git to be removed from favorites after pressing m")
	}
}

// TestFilterFavorites_ShowsOnlyFavorites 测试收藏夹过滤器只显示收藏
func TestFilterFavorites_ShowsOnlyFavorites(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
		{Name: "go", Path: "/usr/bin/go", Type: "executable"},
	}
	// 只收藏 git
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.applyFilter()

	// 切换到收藏夹视图
	model.currentFilter = FilterFavorites
	model.applyFilter()

	if len(model.filtered) != 1 {
		t.Errorf("expected 1 filtered command, got %d", len(model.filtered))
	}

	if len(model.filtered) > 0 && model.filtered[0].Name != "git" {
		t.Errorf("expected git to be the only favorite, got %s", model.filtered[0].Name)
	}
}

// TestListView_ShowsFavoriteIcon 测试列表视图显示收藏标识
func TestListView_ShowsFavoriteIcon(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 100
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.applyFilter()

	view := model.renderListView()

	if !contains(view, "★") {
		t.Error("expected view to contain favorite icon '★'")
	}
}

// TestCategoryBar_ShowsFavoriteCount 测试分类栏显示收藏数量
func TestCategoryBar_ShowsFavoriteCount(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
	}
	// 清空现有收藏并重新添加，确保测试隔离
	model.favorites = &favorites.Favorites{Commands: []string{}}
	model.favorites = favorites.Add(model.favorites, "/usr/bin/git")
	model.favorites = favorites.Add(model.favorites, "/usr/bin/docker")

	categoryBar := model.renderCategoryBar()

	// 检查收藏数量显示正确（2个收藏）
	if !contains(categoryBar, "收藏 2") {
		t.Logf("Actual output: '%s'", categoryBar)
		t.Logf("Favorite count: %d", favorites.Len(model.favorites))
		t.Error("expected category bar to show '收藏 2'")
	}
}

// TestHelpView_ContainsFavoriteHelp 测试帮助视图包含收藏快捷键
func TestHelpView_ContainsFavoriteHelp(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.renderHelpView()

	if !contains(view, "m") {
		t.Error("expected help view to contain 'm' shortcut")
	}

	if !contains(view, "收藏") {
		t.Error("expected help view to contain '收藏'")
	}
}

// TestRecent_AddOnView 测试查看详情时添加到最近使用
func TestRecent_AddOnView(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.searchFocus = false
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
	}
	model.applyFilter()

	// 初始应该没有最近使用
	if model.recent == nil {
		t.Fatal("expected recent to be initialized")
	}

	// 按 Enter 查看详情，应该添加到最近使用
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	typedModel := newModel.(Model)
	if typedModel.recent == nil {
		t.Fatal("expected recent to be initialized after update")
	}

	if !recent.Contains(typedModel.recent, "/usr/bin/git") {
		t.Error("expected git to be in recent after viewing")
	}
}

// TestRecent_FilterShowsRecent 测试最近使用过滤器只显示最近使用
func TestRecent_FilterShowsRecent(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
		{Name: "go", Path: "/usr/bin/go", Type: "executable"},
	}
	// 创建新的 recent 对象，只添加 git
	model.recent = &recent.RecentUsage{
		History: []string{"/usr/bin/git"},
		MaxSize: 20,
	}
	model.applyFilter()

	// 切换到最近使用视图
	model.currentFilter = FilterRecent
	model.applyFilter()

	if len(model.filtered) != 1 {
		t.Errorf("expected 1 filtered command, got %d", len(model.filtered))
	}

	if len(model.filtered) > 0 && model.filtered[0].Name != "git" {
		t.Errorf("expected git to be the only recent, got %s", model.filtered[0].Name)
	}
}

// TestRecent_MoveToFront 测试重复查看时移到最前面
func TestRecent_MoveToFront(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
	}
	// 添加 docker 然后 git
	model.recent = recent.Add(model.recent, "/usr/bin/docker")
	model.recent = recent.Add(model.recent, "/usr/bin/git")
	model.applyFilter()

	// 再次查看 docker（应该移到最前面）
	model.cursor = 1 // docker
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newModel, _ := model.Update(msg)

	typedModel := newModel.(Model)
	history := recent.GetAll(typedModel.recent)

	if len(history) == 0 || history[0] != "/usr/bin/docker" {
		t.Errorf("expected docker to be first after viewing, got %v", history)
	}
}

// TestCategoryBar_ShowsRecentCount 测试分类栏显示最近使用数量
func TestCategoryBar_ShowsRecentCount(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.commands = []scanner.CommandInfo{
		{Name: "git", Path: "/usr/bin/git", Type: "executable"},
		{Name: "docker", Path: "/usr/bin/docker", Type: "executable"},
	}
	// 清空最近使用确保测试隔离
	model.recent = &recent.RecentUsage{History: []string{}, MaxSize: 20}
	model.recent = recent.Add(model.recent, "/usr/bin/git")
	model.recent = recent.Add(model.recent, "/usr/bin/docker")

	categoryBar := model.renderCategoryBar()

	// 检查最近使用数量显示正确（2个）
	if !contains(categoryBar, "最近 2") {
		t.Logf("Actual output: '%s'", categoryBar)
		t.Logf("Recent count: %d", recent.Len(model.recent))
		t.Error("expected category bar to show '最近 2'")
	}
}

// TestHelpView_ContainsRecentHelp 测试帮助视图包含最近使用快捷键
func TestHelpView_ContainsRecentHelp(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	view := model.renderHelpView()

	if !contains(view, "最近") {
		t.Error("expected help view to contain '最近'")
	}
}

// TestTabKey_CyclesAllFilters 测试 Tab 键循环切换所有 5 个过滤器
func TestTabKey_CyclesAllFilters(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 初始状态应该是 FilterAll
	if model.currentFilter != FilterAll {
		t.Errorf("expected initial filter to be FilterAll, got %d", model.currentFilter)
	}

	msg := tea.KeyMsg{Type: tea.KeyTab}

	// Tab: All -> External
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterExternal {
		t.Errorf("expected External after first Tab, got %d", newModelTyped.currentFilter)
	}

	// Tab: External -> Builtin
	newModel2, _ := newModelTyped.Update(msg)
	newModel2Typed := newModel2.(Model)
	if newModel2Typed.currentFilter != FilterBuiltin {
		t.Errorf("expected Builtin after second Tab, got %d", newModel2Typed.currentFilter)
	}

	// Tab: Builtin -> Favorites
	newModel3, _ := newModel2Typed.Update(msg)
	newModel3Typed := newModel3.(Model)
	if newModel3Typed.currentFilter != FilterFavorites {
		t.Errorf("expected Favorites after third Tab, got %d", newModel3Typed.currentFilter)
	}

	// Tab: Favorites -> Recent
	newModel4, _ := newModel3Typed.Update(msg)
	newModel4Typed := newModel4.(Model)
	if newModel4Typed.currentFilter != FilterRecent {
		t.Errorf("expected Recent after fourth Tab, got %d", newModel4Typed.currentFilter)
	}

	// Tab: Recent -> All (循环回起点)
	newModel5, _ := newModel4Typed.Update(msg)
	newModel5Typed := newModel5.(Model)
	if newModel5Typed.currentFilter != FilterAll {
		t.Errorf("expected All after fifth Tab (cycle back), got %d", newModel5Typed.currentFilter)
	}
}

// TestShiftTabKey_ReverseCyclesAllFilters 测试 Shift+Tab 键反向循环切换所有 5 个过滤器
func TestShiftTabKey_ReverseCyclesAllFilters(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 初始状态应该是 FilterAll
	if model.currentFilter != FilterAll {
		t.Errorf("expected initial filter to be FilterAll, got %d", model.currentFilter)
	}

	// Shift+Tab: All -> Recent
	msg := tea.KeyMsg{Type: tea.KeyShiftTab}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)
	if newModelTyped.currentFilter != FilterRecent {
		t.Errorf("expected Recent after first Shift+Tab, got %d", newModelTyped.currentFilter)
	}

	// Shift+Tab: Recent -> Favorites
	newModel2, _ := newModelTyped.Update(msg)
	newModel2Typed := newModel2.(Model)
	if newModel2Typed.currentFilter != FilterFavorites {
		t.Errorf("expected Favorites after second Shift+Tab, got %d", newModel2Typed.currentFilter)
	}

	// Shift+Tab: Favorites -> Builtin
	newModel3, _ := newModel2Typed.Update(msg)
	newModel3Typed := newModel3.(Model)
	if newModel3Typed.currentFilter != FilterBuiltin {
		t.Errorf("expected Builtin after third Shift+Tab, got %d", newModel3Typed.currentFilter)
	}

	// Shift+Tab: Builtin -> External
	newModel4, _ := newModel3Typed.Update(msg)
	newModel4Typed := newModel4.(Model)
	if newModel4Typed.currentFilter != FilterExternal {
		t.Errorf("expected External after fourth Shift+Tab, got %d", newModel4Typed.currentFilter)
	}

	// Shift+Tab: External -> All (循环回起点)
	newModel5, _ := newModel4Typed.Update(msg)
	newModel5Typed := newModel5.(Model)
	if newModel5Typed.currentFilter != FilterAll {
		t.Errorf("expected All after fifth Shift+Tab (cycle back), got %d", newModel5Typed.currentFilter)
	}
}

// TestHelpView_QKeyExits 测试帮助视图按 q 键退出
func TestHelpView_QKeyExits(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.currentView = ViewHelpView

	// 按 q 键应该返回列表视图
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected ViewListView after pressing q in help view, got %d", newModelTyped.currentView)
	}
}

// TestQKey_ExitsSearchWhenInSearchMode 测试 q 键在搜索模式下退出搜索
func TestQKey_ExitsSearchWhenInSearchMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 确保在搜索模式
	model.searchFocus = true

	if !model.searchFocus {
		t.Fatal("expected search focus to be true")
	}

	// 按 q 键应该退出搜索模式，而不是退出应用
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	newModel, _ := model.Update(msg)
	newModelTyped := newModel.(Model)

	if newModelTyped.searchFocus {
		t.Error("expected search focus to be false after pressing q")
	}

	// 确认没有退出应用（currentView 仍然是列表视图）
	if newModelTyped.currentView != ViewListView {
		t.Errorf("expected ViewListView, got %d", newModelTyped.currentView)
	}
}

// TestQKey_QuitsWhenNotInSearchMode 测试 q 键在导航模式下退出应用
func TestQKey_QuitsWhenNotInSearchMode(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	// 确保在导航模式
	model.searchFocus = false

	if model.searchFocus {
		t.Fatal("expected search focus to be false")
	}

	// 按 q 键应该返回 Quit 命令
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	_, cmd := model.Update(msg)

	if cmd == nil {
		t.Error("expected Quit command when pressing q in navigation mode")
	}
}

// ============ Progress 组件 TDD 测试 ============

// TestProgressModel_HasProgressField 测试 Model 有 progress 字段
func TestProgressModel_HasProgressField(t *testing.T) {
	model := NewModel()
	// Model 应该包含 scanProgress 字段
	if model.scanProgress.Percent() < 0 || model.scanProgress.Percent() > 1 {
		t.Errorf("expected progress value between 0 and 1, got %f", model.scanProgress.Percent())
	}
}

// TestProgress_SetProgress 测试设置进度值
func TestProgress_SetProgress(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 设置进度为 50%
	model.scanProgress.SetPercent(0.5)
	if model.scanProgress.Percent() != 0.5 {
		t.Errorf("expected progress 0.5, got %f", model.scanProgress.Percent())
	}
}

// TestProgress_FullProgress 测试进度 100%
func TestProgress_FullProgress(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 设置进度为 100%
	model.scanProgress.SetPercent(1.0)
	if model.scanProgress.Percent() != 1.0 {
		t.Errorf("expected progress 1.0, got %f", model.scanProgress.Percent())
	}
}

// TestProgress_ProgressView 测试进度条视图渲染
func TestProgress_ProgressView(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.scanProgress.SetPercent(0.5)

	// 进度条应该能渲染
	view := model.scanProgress.View()
	if view == "" {
		t.Error("expected non-empty progress view")
	}
}

// TestProgress_ThemeColor 测试进度条主题颜色
func TestProgress_ThemeColor(t *testing.T) {
	// 亮色主题
	styles.SetTheme("light")
	model := NewModel()
	model.scanProgress.SetPercent(0.5)
	view := model.scanProgress.View()
	// 进度条视图不应为空
	if len(view) == 0 {
		t.Error("expected progress view to have content")
	}

	// 暗色主题
	styles.SetTheme("dark")
	model2 := NewModel()
	model2.scanProgress.SetPercent(0.5)
	view2 := model2.scanProgress.View()
	if len(view2) == 0 {
		t.Error("expected progress view to have content in dark theme")
	}
}

// ============ Table 组件 TDD 测试 ============

// TestTableModel_HasTableField 测试 Model 有 table 字段
func TestTableModel_HasTableField(t *testing.T) {
	model := NewModel()
	// Model 应该包含 detailTable 字段
	_ = model.detailTable
}

// TestTable_SetColumns 测试设置表格列
func TestTable_SetColumns(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	cols := []table.Column{
		{Title: "属性", Width: 15},
		{Title: "值", Width: 50},
	}
	model.detailTable.SetColumns(cols)

	if len(model.detailTable.Columns()) != 2 {
		t.Errorf("expected 2 columns, got %d", len(model.detailTable.Columns()))
	}
}

// TestTable_SetRows 测试设置表格行
func TestTable_SetRows(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 先设置列
	cols := []table.Column{
		{Title: "属性", Width: 15},
		{Title: "值", Width: 50},
	}
	model.detailTable.SetColumns(cols)

	// 再设置行
	rows := []table.Row{
		{"命令名", "git"},
		{"路径", "/usr/bin/git"},
	}
	model.detailTable.SetRows(rows)

	if len(model.detailTable.Rows()) != 2 {
		t.Errorf("expected 2 rows, got %d", len(model.detailTable.Rows()))
	}
}

// TestTable_TableView 测试表格视图渲染
func TestTable_TableView(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.width = 80
	model.height = 24

	// 设置表格内容
	cols := []table.Column{
		{Title: "属性", Width: 10},
		{Title: "值", Width: 40},
	}
	model.detailTable.SetColumns(cols)

	rows := []table.Row{
		{"命令名", "git"},
	}
	model.detailTable.SetRows(rows)

	// 表格应该能渲染
	view := model.detailTable.View()
	if view == "" {
		t.Error("expected non-empty table view")
	}
}

// ============ Scrollbar 组件 TDD 测试 ============

// TestScrollbarModel_HasScrollbarField 测试 Model 有 scrollbar 字段
func TestScrollbarModel_HasScrollbarField(t *testing.T) {
	model := NewModel()
	// Model 应该包含 listScrollbar 字段
	_ = model.listScrollbar
}

// TestScrollbar_SetContentHeight 测试设置内容高度
func TestScrollbar_SetContentHeight(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 设置内容高度
	model.listScrollbar.SetContentHeight(100)

	// 应该能正常设置
	_ = model.listScrollbar.View()
}

// TestScrollbar_SetPosition 测试设置滚动位置
func TestScrollbar_SetPosition(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 设置位置
	model.listScrollbar.SetPosition(0.5)

	// 位置应该在 0-1 之间
	pos := model.listScrollbar.Position()
	if pos < 0 || pos > 1 {
		t.Errorf("expected position between 0 and 1, got %f", pos)
	}
}

// TestScrollbar_ScrollbarView 测试滚动条视图渲染
func TestScrollbar_ScrollbarView(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.height = 24

	// 设置内容高度大于可视区域
	model.listScrollbar.SetContentHeight(100)
	model.listScrollbar.SetPosition(0.5)

	// 滚动条应该能渲染
	view := model.listScrollbar.View()
	if view == "" {
		t.Error("expected non-empty scrollbar view")
	}
}

// TestScrollbar_BoundaryPosition 测试滚动位置边界处理
func TestScrollbar_BoundaryPosition(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 位置 < 0 应该被调整为 0
	model.listScrollbar.SetPosition(-0.5)
	if model.listScrollbar.Position() != 0 {
		t.Errorf("expected position 0, got %f", model.listScrollbar.Position())
	}

	// 位置 > 1.0 应该被调整为 1.0
	model.listScrollbar.SetPosition(1.5)
	if model.listScrollbar.Position() != 1.0 {
		t.Errorf("expected position 1.0, got %f", model.listScrollbar.Position())
	}
}

// TestScrollbar_HideWhenContentFits 测试内容可完全显示时隐藏滚动条
func TestScrollbar_HideWhenContentFits(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()
	model.height = 24

	// 内容高度小于可视区域
	model.listScrollbar.SetContentHeight(10)

	// 滚动条应该隐藏（返回空字符串）
	view := model.listScrollbar.View()
	if view != "" {
		t.Error("expected empty scrollbar view when content fits")
	}
}

// TestScrollbar_ThemeColors 测试滚动条主题颜色适配
func TestScrollbar_ThemeColors(t *testing.T) {
	// 亮色主题
	styles.SetTheme("light")
	model1 := NewModel()
	model1.height = 24
	model1.listScrollbar.SetContentHeight(100)
	model1.listScrollbar.SetPosition(0.5)
	view1 := model1.listScrollbar.View()
	if len(view1) == 0 {
		t.Error("expected non-empty scrollbar view in light theme")
	}

	// 暗色主题
	styles.SetTheme("dark")
	model2 := NewModel()
	model2.height = 24
	model2.listScrollbar.SetContentHeight(100)
	model2.listScrollbar.SetPosition(0.5)
	view2 := model2.listScrollbar.View()
	if len(view2) == 0 {
		t.Error("expected non-empty scrollbar view in dark theme")
	}
}

// TestScrollbar_SetVisibleHeight 测试设置可视区域高度
func TestScrollbar_SetVisibleHeight(t *testing.T) {
	styles.SetTheme("light")
	model := NewModel()

	// 设置可视高度
	model.listScrollbar.SetVisibleHeight(20)

	// 应该能正常设置
	_ = model.listScrollbar.View()
}

