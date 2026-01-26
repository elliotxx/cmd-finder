package cmdfinder

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/elliotxx/cmd-finder/internal/cache"
	"github.com/elliotxx/cmd-finder/internal/favorites"
	"github.com/elliotxx/cmd-finder/internal/fuzzy"
	"github.com/elliotxx/cmd-finder/internal/recent"
	"github.com/elliotxx/cmd-finder/internal/scanner"
	"github.com/elliotxx/cmd-finder/internal/styles"
	"github.com/elliotxx/cmd-finder/internal/ui"
)

// View 视图类型
type View int

const (
	ViewListView View = iota
	ViewDetailView
	ViewHelpView
)

// Filter 过滤器类型
type Filter int

const (
	FilterAll Filter = iota
	FilterExternal
	FilterBuiltin
	FilterFavorites
	FilterRecent
)

// ThemeMode 主题模式
type ThemeMode int

const (
	ThemeLight ThemeMode = iota
	ThemeDark
)

// String 返回主题模式的字符串表示
func (m ThemeMode) String() string {
	if m == ThemeDark {
		return "dark"
	}
	return "light"
}

// SetFromString 从字符串设置主题模式
func (m *ThemeMode) SetFromString(s string) {
	if s == "dark" {
		*m = ThemeDark
	} else {
		*m = ThemeLight
	}
}

// SearchMode 搜索模式
type SearchMode int

const (
	SearchExact SearchMode = iota
	SearchFuzzy
)

// String 返回搜索模式的字符串表示
func (m SearchMode) String() string {
	if m == SearchFuzzy {
		return "模糊"
	}
	return "精确"
}

// Model 主模型
type Model struct {
	// 数据
	commands      []scanner.CommandInfo
	builtins      []string
	filtered      []scanner.CommandInfo
	cache         *cache.Cache
	favorites     *favorites.Favorites
	recent        *recent.RecentUsage

	// UI 状态
	currentView   View
	currentFilter Filter
	cursor        int
	scroll        int
	searchInput   textinput.Model
	searchFocus   bool
	searchMode    SearchMode
	selectedCmd   *scanner.CommandInfo
	themeMode     ThemeMode

	// 扫描状态
	scanning      bool
	scanningFrame int
	opacity       float64

	// UI 组件
	loadingSpinner  spinner.Model
	scanProgress    progress.Model
	detailTable     table.Model
	listScrollbar   ui.ScrollbarModel

	// 尺寸
	width  int
	height int

	// 消息
	statusMsg  string
	statusTime time.Time
	cacheTime  time.Time
}

// TickMsg 定时器消息
type TickMsg time.Time

// ScanCompleteMsg 扫描完成消息
type ScanCompleteMsg struct {
	Commands []scanner.CommandInfo
	Builtins []string
	Errors   []string
}

// ScanErrMsg 扫描错误消息
type ScanErrMsg struct {
	Error error
}

// CacheLoadedMsg 缓存加载完成消息
type CacheLoadedMsg struct {
	Commands  []scanner.CommandInfo
	Builtins  []string
	ScannedAt time.Time
}

// NewModel 创建新模型
func NewModel() Model {
	c, err := cache.NewCache()
	if err != nil {
		c = nil
	}

	// 从缓存加载主题设置
	themeMode := ThemeLight
	if c != nil {
		configuredTheme := c.GetTheme()
		if configuredTheme == "" || configuredTheme == "auto" {
			// 自动检测终端主题
			detectedTheme := styles.DetectThemeFromTerminal()
			// 检测到暗色主题或无法检测时，默认使用暗色主题
			// 因为大多数开发者偏好暗色终端
			if detectedTheme == "dark" || detectedTheme == "unknown" {
				themeMode = ThemeDark
			}
		} else if configuredTheme == "dark" {
			themeMode = ThemeDark
		}
		// configuredTheme == "light" 时保持默认 ThemeLight
	}

	// 应用主题
	styles.SetTheme(themeMode.String())

	// 加载收藏夹
	favs, _ := favorites.Load()

	// 加载最近使用记录
	recentUsage, _ := recent.Load()

	return Model{
		commands:      make([]scanner.CommandInfo, 0),
		builtins:      make([]string, 0),
		filtered:      make([]scanner.CommandInfo, 0),
		cache:         c,
		favorites:     favs,
		recent:        recentUsage,
		currentView:   ViewListView,
		currentFilter: FilterAll,
		cursor:        0,
		scroll:        0,
		searchInput:   ui.NewTextInput("搜索命令..."),
		searchFocus:   true,
		searchMode:    SearchExact,
		themeMode:     themeMode,
		scanning:      false,
		scanningFrame: 0,
		opacity:       0.0,
		loadingSpinner:  ui.NewSpinner(),
		scanProgress:    progress.New(),
		detailTable:     table.New(),
		listScrollbar:   ui.NewScrollbar(),
		width:           80,
		height:          24,
	}
}

// Init 初始化
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.loadCacheOrScan(),
		tea.Tick(time.Second/30, func(t time.Time) tea.Msg {
			return TickMsg(t)
		}),
	)
}

// loadCacheOrScan 加载缓存或开始扫描
func (m Model) loadCacheOrScan() tea.Cmd {
	return func() tea.Msg {
		if m.cache == nil {
			return doScan()
		}

		data, err := m.cache.Load()
		if err != nil || data == nil {
			return doScan()
		}

		// 合并 builtins 到 commands
		commands := mergeBuiltinsWithCommands(data.Commands, data.Builtins)

		return CacheLoadedMsg{
			Commands:  commands,
			Builtins:  data.Builtins,
			ScannedAt: data.ScannedAt,
		}
	}
}

// doScan 执行扫描
func doScan() tea.Msg {
	result, err := scanner.Scan()
	if err != nil {
		return ScanErrMsg{Error: err}
	}
	return ScanCompleteMsg{
		Commands: result.Commands,
		Builtins: result.Builtins,
		Errors:   result.Errors,
	}
}

// mergeBuiltinsWithCommands 合并内置命令到命令列表
func mergeBuiltinsWithCommands(commands []scanner.CommandInfo, builtins []string) []scanner.CommandInfo {
	result := make([]scanner.CommandInfo, 0, len(commands)+len(builtins))
	result = append(result, commands...)

	for _, builtin := range builtins {
		cmd := scanner.CommandInfo{
			Name:      builtin,
			Path:      "(builtin)",
			Size:      0,
			Mode:      "-r-xr-xr-x",
			Type:      "builtin",
			SourceDir: "shell",
			ScannedAt: time.Now(),
		}
		result = append(result, cmd)
	}

	// 按名称排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result
}

// Update 更新
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case TickMsg:
		m.scanningFrame++
		if m.opacity < 1.0 {
			m.opacity += 0.05
			if m.opacity > 1.0 {
				m.opacity = 1.0
			}
		}
		// 更新 spinner
		var cmd tea.Cmd
		m.loadingSpinner, cmd = m.loadingSpinner.Update(msg)
		return m, tea.Batch(cmd, tea.Tick(time.Second/30, func(t time.Time) tea.Msg {
			return TickMsg(t)
		}))

	case ScanCompleteMsg:
		m.scanning = false
		m.commands = mergeBuiltinsWithCommands(msg.Commands, msg.Builtins)
		m.applyFilter()

		// 保存缓存
		if m.cache != nil {
			m.cache.Save(msg.Commands, msg.Builtins)
		}

		m.setStatus(fmt.Sprintf("扫描完成，找到 %d 个命令", len(m.commands)))
		return m, nil

	case CacheLoadedMsg:
		m.commands = msg.Commands
		m.builtins = msg.Builtins
		m.cacheTime = msg.ScannedAt
		m.applyFilter()
		m.setStatus(fmt.Sprintf("从缓存加载 %d 个命令", len(m.commands)))
		return m, nil

	case ScanErrMsg:
		m.scanning = false
		m.setStatus(fmt.Sprintf("扫描错误: %v", msg.Error))
		return m, nil
	}

	return m, nil
}

// handleKeyMsg 处理键盘消息
func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 处理 Ctrl+C 退出
	if msg.Type == tea.KeyCtrlC {
		return m, m.saveThemeAndQuit()
	}

	// 处理 Ctrl+T 切换主题
	if msg.Type == tea.KeyCtrlT {
		return m.toggleTheme()
	}

	// 处理 Ctrl+F 切换搜索模式
	if msg.Type == tea.KeyCtrlF {
		return m.toggleSearchMode()
	}

	// 根据当前视图处理
	switch m.currentView {
	case ViewListView:
		return m.handleListViewKeys(msg)
	case ViewDetailView:
		return m.handleDetailViewKeys(msg)
	case ViewHelpView:
		return m.handleHelpViewKeys(msg)
	}

	return m, nil
}

// handleListViewKeys 处理列表视图的键盘消息
func (m Model) handleListViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit

	case tea.KeyTab:
		// Tab 循环切换过滤器
		m.cycleFilter()
		m.cursor = 0
		m.scroll = 0
		return m, nil

	case tea.KeyShiftTab:
		// Shift+Tab 反向循环切换过滤器
		m.cycleFilterReverse()
		m.cursor = 0
		m.scroll = 0
		return m, nil

	case tea.KeyEsc, tea.KeyCtrlQ:
		if m.searchFocus {
			// 退出搜索模式，进入导航模式（不清除搜索内容）
			m.searchFocus = false
			return m, nil
		}
		// 导航模式下退出应用
		return m, tea.Quit

	case tea.KeyBackspace:
		if m.searchFocus {
			// 让 textinput 处理退格
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			m.applyFilter()
			return m, cmd
		}

	case tea.KeyCtrlU:
		if m.searchFocus {
			m.searchInput.Reset()
			m.applyFilter()
			return m, nil
		}

	case tea.KeyEnter:
		if m.cursor < len(m.filtered) {
			m.selectedCmd = &m.filtered[m.cursor]
			m.currentView = ViewDetailView
			// 记录到最近使用
			if m.recent != nil {
				m.recent = recent.Add(m.recent, m.selectedCmd.Path)
				recent.Save(m.recent)
			}
		}
		return m, nil

	case 'j', tea.KeyDown:
		m.moveCursor(1)
		return m, nil

	case 'k', tea.KeyUp:
		m.moveCursor(-1)
		return m, nil

	case tea.KeyRunes:
		if m.searchFocus {
			// q 键在搜索模式下退出搜索（和 ESC 行为一致）
			if len(msg.Runes) > 0 && msg.Runes[0] == 'q' {
				m.searchFocus = false
				return m, nil
			}
			// 让 textinput 处理字符输入
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			m.applyFilter()
			return m, cmd
		}

		// 处理非搜索模式下的字符按键
		if len(msg.Runes) > 0 {
			switch msg.Runes[0] {
			case 'q':
				// q 键行为和 ESC 一样：搜索模式下退出搜索，导航模式下退出应用
				if m.searchFocus {
					m.searchFocus = false
					return m, nil
				}
				return m, tea.Quit
			case '?':
				m.currentView = ViewHelpView
				return m, nil
			case '/':
				m.searchFocus = true
				return m, nil
			case 'i':
				// vim 模式下按 i 聚焦搜索框
				m.searchFocus = true
				return m, nil
			case 'r':
				m.scanning = true
				return m, func() tea.Msg {
					return doScan()
				}
			case 'j':
				m.moveCursor(1)
				return m, nil
			case 'k':
				m.moveCursor(-1)
				return m, nil
			case 'l':
				if m.cursor < len(m.filtered) {
					m.selectedCmd = &m.filtered[m.cursor]
					m.currentView = ViewDetailView
				}
				return m, nil
			case '1':
				m.currentFilter = FilterAll
				m.applyFilter()
				m.cursor = 0
				m.scroll = 0
				return m, nil
			case '2':
				m.currentFilter = FilterExternal
				m.applyFilter()
				m.cursor = 0
				m.scroll = 0
				return m, nil
			case '3':
				m.currentFilter = FilterBuiltin
				m.applyFilter()
				m.cursor = 0
				m.scroll = 0
				return m, nil
			case '4':
				m.currentFilter = FilterFavorites
				m.applyFilter()
				m.cursor = 0
				m.scroll = 0
				return m, nil
			case '5':
				m.currentFilter = FilterRecent
				m.applyFilter()
				m.cursor = 0
				m.scroll = 0
				return m, nil
			case 'm':
				return m.toggleFavorite()
			}
		}
	}

	return m, nil
}

// handleDetailViewKeys 处理详情视图的键盘消息
func (m Model) handleDetailViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc, tea.KeyCtrlQ:
		m.currentView = ViewListView
		// 返回列表后保持 vim 模式（searchFocus = false）
		return m, nil

	case tea.KeyRunes:
		// 处理 h 键返回列表
		if len(msg.Runes) > 0 {
			switch msg.Runes[0] {
			case 'h':
				m.currentView = ViewListView
				return m, nil
			case 'q':
				return m, tea.Quit
			}
		}

	case tea.KeyEnter:
		if m.selectedCmd != nil {
			// 按 Enter 复制路径到剪贴板
			return m, m.copyCommandPath(*m.selectedCmd)
		}
	}

	return m, nil
}

// handleHelpViewKeys 处理帮助视图的键盘消息
func (m Model) handleHelpViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc, tea.KeyCtrlQ:
		m.currentView = ViewListView
		return m, nil
	case tea.KeyRunes:
		// 处理字符键
		if len(msg.Runes) > 0 {
			switch msg.Runes[0] {
			case 'q', '?':
				m.currentView = ViewListView
				return m, nil
			}
		}
	}

	return m, nil
}

// cycleFilter 循环切换过滤器（正向）
func (m *Model) cycleFilter() {
	switch m.currentFilter {
	case FilterAll:
		m.currentFilter = FilterExternal
	case FilterExternal:
		m.currentFilter = FilterBuiltin
	case FilterBuiltin:
		m.currentFilter = FilterFavorites
	case FilterFavorites:
		m.currentFilter = FilterRecent
	case FilterRecent:
		m.currentFilter = FilterAll
	}
	m.applyFilter()
}

// cycleFilterReverse 循环切换过滤器（反向）
func (m *Model) cycleFilterReverse() {
	switch m.currentFilter {
	case FilterAll:
		m.currentFilter = FilterRecent
	case FilterRecent:
		m.currentFilter = FilterFavorites
	case FilterFavorites:
		m.currentFilter = FilterBuiltin
	case FilterBuiltin:
		m.currentFilter = FilterExternal
	case FilterExternal:
		m.currentFilter = FilterAll
	}
	m.applyFilter()
}

// moveCursor 移动光标
func (m *Model) moveCursor(delta int) {
	if len(m.filtered) == 0 {
		return
	}

	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}

	// 自动滚动
	visibleHeight := m.height - 8 // 减去头部、搜索框、分类、底部
	if visibleHeight < 5 {
		visibleHeight = 5
	}

	if m.cursor < m.scroll {
		m.scroll = m.cursor
	} else if m.cursor >= m.scroll+visibleHeight {
		m.scroll = m.cursor - visibleHeight + 1
	}
}

// applyFilter 应用当前过滤器
func (m *Model) applyFilter() {
	m.filtered = make([]scanner.CommandInfo, 0)

	// 特殊过滤器：收藏夹和最近使用
	if m.currentFilter == FilterFavorites {
		if m.favorites == nil {
			return
		}
		// 按收藏顺序添加命令
		for _, cmdPath := range m.favorites.Commands {
			for _, cmd := range m.commands {
				if cmd.Path == cmdPath {
					m.filtered = append(m.filtered, cmd)
					break
				}
			}
		}
		m.cursor = 0
		m.scroll = 0
		return
	}

	if m.currentFilter == FilterRecent {
		if m.recent == nil {
			return
		}
		// 按最近使用顺序添加命令
		for _, cmdPath := range m.recent.History {
			for _, cmd := range m.commands {
				if cmd.Path == cmdPath {
					m.filtered = append(m.filtered, cmd)
					break
				}
			}
		}
		m.cursor = 0
		m.scroll = 0
		return
	}

	// 收集类型过滤后的命令
	typeFiltered := make([]scanner.CommandInfo, 0)
	for _, cmd := range m.commands {
		// 应用类型过滤
		switch m.currentFilter {
		case FilterExternal:
			if cmd.Type == "builtin" {
				continue
			}
		case FilterBuiltin:
			if cmd.Type != "builtin" {
				continue
			}
		}
		typeFiltered = append(typeFiltered, cmd)
	}

	// 应用搜索过滤
	searchText := m.searchInput.Value()
	if searchText == "" {
		m.filtered = typeFiltered
	} else if m.searchMode == SearchFuzzy {
		// 模糊搜索
		names := make([]string, len(typeFiltered))
		for i, cmd := range typeFiltered {
			names[i] = cmd.Name
		}

		results := fuzzy.Search(searchText, names, 100)
		resultMap := make(map[string]bool)
		for _, r := range results {
			resultMap[r.Original] = true
		}

		for _, cmd := range typeFiltered {
			if resultMap[cmd.Name] {
				m.filtered = append(m.filtered, cmd)
			}
		}
	} else {
		// 精确搜索（原有逻辑）
		for _, cmd := range typeFiltered {
			if strings.Contains(strings.ToLower(cmd.Name), strings.ToLower(searchText)) {
				m.filtered = append(m.filtered, cmd)
			}
		}
	}

	// 重置光标
	m.cursor = 0
	m.scroll = 0
}

// setStatus 设置状态消息
func (m *Model) setStatus(msg string) {
	m.statusMsg = msg
	m.statusTime = time.Now()
}

// copyCommandPath 复制命令路径到剪贴板
func (m Model) copyCommandPath(cmd scanner.CommandInfo) tea.Cmd {
	return func() tea.Msg {
		// 调用剪贴板复制
		err := copyToClipboard(cmd.Path)
		if err == nil {
			m.setStatus(fmt.Sprintf("已复制: %s", cmd.Path))
		} else {
			m.setStatus(fmt.Sprintf("复制失败: %s", cmd.Path))
		}
		return nil
	}
}

// copyToClipboard 将文本复制到剪贴板
func copyToClipboard(text string) error {
	// 检测是否是 macOS
	if runtime.GOOS == "darwin" {
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	// 其他系统暂不支持
	return nil
}

// executeCommand 执行命令
func (m Model) executeCommand(cmd scanner.CommandInfo) tea.Cmd {
	return func() tea.Msg {
		// 保存主题设置
		if m.cache != nil {
			m.cache.SaveTheme(m.themeMode.String())
		}

		// 退出 alt screen，恢复标准终端
		fmt.Print(tea.ExitAltScreen())

		// 对于内置命令，通过 shell 执行
		if cmd.Type == "builtin" || cmd.Path == "(builtin)" {
			shell := os.Getenv("SHELL")
			if shell == "" {
				shell = "/bin/sh"
			}
			execCmd := exec.Command(shell, "-c", cmd.Name)
			execCmd.Stdin = os.Stdin
			execCmd.Stdout = os.Stdout
			execCmd.Stderr = os.Stderr
			execCmd.Run()
		} else {
			// 外部命令直接执行
			execCmd := exec.Command(cmd.Name)
			execCmd.Stdin = os.Stdin
			execCmd.Stdout = os.Stdout
			execCmd.Stderr = os.Stderr
			execCmd.Run()
		}

		// 直接退出程序
		os.Exit(0)
		return nil
	}
}

// toggleTheme 切换主题
func (m Model) toggleTheme() (Model, tea.Cmd) {
	if m.themeMode == ThemeLight {
		m.themeMode = ThemeDark
	} else {
		m.themeMode = ThemeLight
	}

	// 应用主题
	styles.ToggleTheme()
	m.setStatus(fmt.Sprintf("切换到%s主题", m.themeMode.String()))

	return m, nil
}

// toggleSearchMode 切换搜索模式
func (m Model) toggleSearchMode() (Model, tea.Cmd) {
	if m.searchMode == SearchExact {
		m.searchMode = SearchFuzzy
	} else {
		m.searchMode = SearchExact
	}

	m.setStatus(fmt.Sprintf("搜索模式: %s", m.searchMode.String()))
	m.applyFilter()

	return m, nil
}

// toggleFavorite 收藏/取消收藏当前命令
func (m Model) toggleFavorite() (Model, tea.Cmd) {
	if m.cursor >= len(m.filtered) || m.favorites == nil {
		return m, nil
	}

	cmd := m.filtered[m.cursor]
	cmdPath := cmd.Path

	if favorites.Contains(m.favorites, cmdPath) {
		m.favorites = favorites.Remove(m.favorites, cmdPath)
		m.setStatus(fmt.Sprintf("取消收藏: %s", cmd.Name))
	} else {
		m.favorites = favorites.Add(m.favorites, cmdPath)
		m.setStatus(fmt.Sprintf("已收藏: %s", cmd.Name))
	}

	// 保存收藏
	favorites.Save(m.favorites)

	// 如果当前在收藏夹视图，刷新列表
	if m.currentFilter == FilterFavorites {
		m.applyFilter()
	}

	return m, nil
}

// saveThemeAndQuit 保存主题设置并退出
func (m Model) saveThemeAndQuit() tea.Cmd {
	return func() tea.Msg {
		if m.cache != nil {
			m.cache.SaveTheme(m.themeMode.String())
		}
		return nil
	}
}

// calculateModalDimensions 计算模态对话框的尺寸
//
// 宽度为终端宽度的 40%，最小 50 字符
// 高度根据内容自适应，最小 10 行
// width: 终端宽度
// height: 终端高度
// 返回: ModalDimensions 包含计算后的宽度和高度
func calculateModalDimensions(width, height int) ui.ModalDimensions {
	// 宽度 = 终端宽度 × 40%，最小 50 字符
	modalWidth := int(float64(width) * 0.4)
	if modalWidth < 50 {
		modalWidth = 50
	}

	// 高度根据内容自适应，最小 10 行
	// 详情内容通常 8-10 行，帮助内容 15-20 行
	modalHeight := 15 // 默认高度
	if height < 15 {
		modalHeight = 10
	}

	return ui.ModalDimensions{
		Width:  modalWidth,
		Height: modalHeight,
	}
}

// createModal 创建并配置模态对话框
//
// title:   模态框标题
// content: 模态框内容
// footer:  页脚文本
// dims:    模态框尺寸
// 返回: 配置好的 ModalModel
func createModal(title, content, footer string, dims ui.ModalDimensions) ui.ModalModel {
	return ui.NewModalWithContent(title, content, footer, dims.Width, dims.Height)
}

// View 渲染
func (m Model) View() string {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}

	switch m.currentView {
	case ViewDetailView:
		return m.renderDetailView()
	case ViewHelpView:
		return m.renderHelpView()
	default:
		return m.renderListView()
	}
}

// renderListView 渲染列表视图
func (m Model) renderListView() string {
	var b strings.Builder
	theme := styles.GetCurrentTheme()

	// 标题栏
	title := styles.GetTitleStyle().Render("🔍 Binary Command Finder")
	if m.width > len(title)+20 {
		title += lipgloss.NewStyle().Foreground(theme.Muted).Render(" [? 帮助]")
	}
	b.WriteString(title)
	b.WriteString("\n\n")

	// 搜索框
	searchLabel := styles.GetCategoryLabelStyle().Render("搜索:")
	var searchBox string
	if m.searchFocus {
		searchBox = m.searchInput.View()
	} else if m.searchInput.Value() == "" {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render("(按 / 搜索)")
	} else {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render(m.searchInput.Value())
	}
	b.WriteString(searchLabel + " " + searchBox)
	b.WriteString("\n\n")

	// 分类统计栏
	b.WriteString(m.renderCategoryBar())
	b.WriteString("\n\n")

	// 命令列表
	visibleHeight := m.height - 10
	if visibleHeight < 5 {
		visibleHeight = 5
	}

	if m.scanning {
		b.WriteString(m.renderScanning())
	} else if len(m.filtered) == 0 {
		b.WriteString(styles.GetDimmedItemStyle().Render("没有找到命令"))
	} else {
		start := m.scroll
		end := start + visibleHeight
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := start; i < end; i++ {
			cmd := m.filtered[i]
			var itemStyle lipgloss.Style
			if i == m.cursor {
				itemStyle = styles.GetSelectedItemStyle()
			} else {
				itemStyle = styles.GetNormalItemStyle()
			}

			// 获取图标
			icon := styles.Icons.External
			if cmd.Type == "builtin" {
				icon = styles.Icons.Builtin
			} else if cmd.Type == "symlink" {
				icon = styles.Icons.Symlink
			}

			// 检查是否已收藏
			favIcon := ""
			if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
				favIcon = "★ "
			}

			// 截断路径
			path := cmd.Path
			maxPathLen := m.width - 35
			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
			b.WriteString(itemStyle.Width(m.width - 4).Render(item))
			b.WriteString("\n")
		}
	}

	// 更新滚动条
	totalItems := len(m.filtered)
	if totalItems > 0 && visibleHeight > 0 {
		m.listScrollbar.SetContentHeight(totalItems)
		m.listScrollbar.SetVisibleHeight(visibleHeight)
		// 计算滚动位置 (0.0 - 1.0)
		if totalItems > visibleHeight {
			scrollPos := float64(m.scroll) / float64(totalItems - visibleHeight)
			m.listScrollbar.SetPosition(scrollPos)
		} else {
			m.listScrollbar.SetPosition(0)
		}
	}

	b.WriteString("\n")

	// 底部状态栏
	b.WriteString(m.renderStatusBar())

	// 渲染滚动条（如果有需要）
	listView := b.String()
	if m.listScrollbar.View() != "" {
		listView += m.listScrollbar.View()
	}

	return listView
}

// renderCategoryBar 渲染分类栏
func (m Model) renderCategoryBar() string {
	externalCount := 0
	builtinCount := 0
	for _, cmd := range m.commands {
		if cmd.Type == "builtin" {
			builtinCount++
		} else {
			externalCount++
		}
	}

	filterStyle := styles.GetCategoryLabelStyle()
	activeStyle := styles.GetCategoryActiveStyle()

	all := "全部"
	if m.currentFilter == FilterAll {
		all = activeStyle.Render("□ 全部 " + fmt.Sprint(len(m.commands)))
	} else {
		all = filterStyle.Render("□ 全部 " + fmt.Sprint(len(m.commands)))
	}

	ext := "外部"
	if m.currentFilter == FilterExternal {
		ext = activeStyle.Render("□ 外部 " + fmt.Sprint(externalCount))
	} else {
		ext = filterStyle.Render("□ 外部 " + fmt.Sprint(externalCount))
	}

	bln := "内置"
	if m.currentFilter == FilterBuiltin {
		bln = activeStyle.Render("□ 内置 " + fmt.Sprint(builtinCount))
	} else {
		bln = filterStyle.Render("□ 内置 " + fmt.Sprint(builtinCount))
	}

	// 收藏夹
	favCount := 0
	if m.favorites != nil {
		favCount = favorites.Len(m.favorites)
	}
	fav := "收藏"
	if m.currentFilter == FilterFavorites {
		fav = activeStyle.Render("★ 收藏 " + fmt.Sprint(favCount))
	} else {
		fav = filterStyle.Render("★ 收藏 " + fmt.Sprint(favCount))
	}

	// 最近使用
	recentCount := 0
	if m.recent != nil {
		recentCount = recent.Len(m.recent)
	}
	rec := "最近"
	if m.currentFilter == FilterRecent {
		rec = activeStyle.Render("🕐 最近 " + fmt.Sprint(recentCount))
	} else {
		rec = filterStyle.Render("🕐 最近 " + fmt.Sprint(recentCount))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, all, "  ", ext, "  ", bln, "  ", fav, "  ", rec)
}

// renderScanning 渲染扫描中状态
func (m Model) renderScanning() string {
	return m.loadingSpinner.View() + " 正在扫描系统命令..."
}

// renderDimmedListView 渲染暗淡的列表视图（用于模态框下方）
//
// 当模态框打开时，底层列表使用暗淡效果渲染，
// 让用户能够感知当前列表状态和上下文，但明确主次关系。
func (m Model) renderDimmedListView() string {
	var b strings.Builder
	theme := styles.GetCurrentTheme()
	dimmedStyle := styles.GetDimmedItemStyle()

	// 标题栏（暗淡）
	title := styles.GetTitleStyle().Render("🔍 Binary Command Finder")
	if m.width > len(title)+20 {
		title += lipgloss.NewStyle().Foreground(theme.Muted).Render(" [? 帮助]")
	}
	b.WriteString(dimmedStyle.Render(title))
	b.WriteString("\n\n")

	// 搜索框（暗淡）
	searchLabel := styles.GetCategoryLabelStyle().Render("搜索:")
	var searchBox string
	if m.searchInput.Value() == "" {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render("(按 / 搜索)")
	} else {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render(m.searchInput.Value())
	}
	b.WriteString(dimmedStyle.Render(searchLabel + " " + searchBox))
	b.WriteString("\n\n")

	// 分类统计栏（暗淡）
	b.WriteString(m.renderDimmedCategoryBar())
	b.WriteString("\n\n")

	// 命令列表（暗淡）- 显示更多项目，但被模态框覆盖
	visibleHeight := m.height - 10
	if visibleHeight < 5 {
		visibleHeight = 5
	}

	if m.scanning {
		b.WriteString(dimmedStyle.Render(m.loadingSpinner.View() + " 正在扫描系统命令..."))
	} else if len(m.filtered) == 0 {
		b.WriteString(dimmedStyle.Render("没有找到命令"))
	} else {
		start := m.scroll
		end := start + visibleHeight
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := start; i < end; i++ {
			cmd := m.filtered[i]
			var itemStyle lipgloss.Style
			if i == m.cursor {
				// 选中项使用暗淡的选中样式（仍可辨识，但与模态区分）
				itemStyle = lipgloss.NewStyle().
					Foreground(theme.Foreground).
					Background(theme.SelectedBg).
					Padding(0, 1).
					Bold(true)
			} else {
				// 普通项使用暗淡样式
				itemStyle = dimmedStyle
			}

			// 获取图标
			icon := styles.Icons.External
			if cmd.Type == "builtin" {
				icon = styles.Icons.Builtin
			} else if cmd.Type == "symlink" {
				icon = styles.Icons.Symlink
			}

			// 检查是否已收藏
			favIcon := ""
			if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
				favIcon = "★ "
			}

			// 截断路径
			path := cmd.Path
			maxPathLen := m.width - 35
			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
			b.WriteString(itemStyle.Width(m.width - 4).Render(item))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// 底部状态栏（暗淡）
	searchModeStr := m.searchMode.String()
	left := fmt.Sprintf("↓↑:导航  Tab:切换标签  Enter:详情  /:搜索  r:刷新  ?:帮助  Ctrl+T:主题  Ctrl+F:%s模式", searchModeStr)
	right := ""

	if m.searchInput.Value() != "" {
		right = fmt.Sprintf("[%s] 匹配: %d", searchModeStr, len(m.filtered))
	} else if !m.cacheTime.IsZero() {
		right = fmt.Sprintf("缓存: %s", m.cacheTime.Format("15:04:05"))
	}

	if !m.statusTime.IsZero() && time.Since(m.statusTime) < 5*time.Second {
		right = m.statusMsg
	}

	statusBar := styles.GetHelpTextStyle().Width(m.width - 4).Render(left)
	if right != "" {
		statusBar += lipgloss.NewStyle().Foreground(theme.Muted).Render("  " + right)
	}
	b.WriteString(dimmedStyle.Render(statusBar))

	return b.String()
}

// renderDimmedCategoryBar 渲染暗淡的分类栏
func (m Model) renderDimmedCategoryBar() string {
	externalCount := 0
	builtinCount := 0
	for _, cmd := range m.commands {
		if cmd.Type == "builtin" {
			builtinCount++
		} else {
			externalCount++
		}
	}

	dimmedStyle := styles.GetDimmedItemStyle()
	filterStyle := lipgloss.NewStyle().Foreground(styles.GetCurrentTheme().Muted).Padding(0, 1)
	activeStyle := lipgloss.NewStyle().Foreground(styles.GetCurrentTheme().Foreground).Background(styles.GetCurrentTheme().SelectedBg).Padding(0, 1)

	all := "全部"
	if m.currentFilter == FilterAll {
		all = activeStyle.Render("□ 全部 " + fmt.Sprint(len(m.commands)))
	} else {
		all = filterStyle.Render("□ 全部 " + fmt.Sprint(len(m.commands)))
	}

	ext := "外部"
	if m.currentFilter == FilterExternal {
		ext = activeStyle.Render("□ 外部 " + fmt.Sprint(externalCount))
	} else {
		ext = filterStyle.Render("□ 外部 " + fmt.Sprint(externalCount))
	}

	bln := "内置"
	if m.currentFilter == FilterBuiltin {
		bln = activeStyle.Render("□ 内置 " + fmt.Sprint(builtinCount))
	} else {
		bln = filterStyle.Render("□ 内置 " + fmt.Sprint(builtinCount))
	}

	// 收藏夹
	favCount := 0
	if m.favorites != nil {
		favCount = favorites.Len(m.favorites)
	}
	fav := "收藏"
	if m.currentFilter == FilterFavorites {
		fav = activeStyle.Render("★ 收藏 " + fmt.Sprint(favCount))
	} else {
		fav = filterStyle.Render("★ 收藏 " + fmt.Sprint(favCount))
	}

	// 最近使用
	recentCount := 0
	if m.recent != nil {
		recentCount = recent.Len(m.recent)
	}
	rec := "最近"
	if m.currentFilter == FilterRecent {
		rec = activeStyle.Render("🕐 最近 " + fmt.Sprint(recentCount))
	} else {
		rec = filterStyle.Render("🕐 最近 " + fmt.Sprint(recentCount))
	}

	return dimmedStyle.Render(lipgloss.JoinHorizontal(lipgloss.Top, all, "  ", ext, "  ", bln, "  ", fav, "  ", rec))
}

// renderListWithModal 渲染列表，模态框通过 ANSI 转义序列定位
func (m Model) renderListWithModal(modalView string, modalDims ui.ModalDimensions, modalTop, modalLeft int) string {
	var b strings.Builder
	theme := styles.GetCurrentTheme()
	dimmedStyle := styles.GetDimmedItemStyle()

	// 1. 渲染列表的前半部分（直到模态框位置）
	// 模态框从 modalTop 行开始
	// 列表头部占用的行数：标题(1) + 空(1) + 搜索(1) + 空(1) + 分类(1) + 空(1) = 6 行
	headerLines := 6

	// 标题栏
	title := styles.GetTitleStyle().Render("🔍 Binary Command Finder")
	if m.width > len(title)+20 {
		title += lipgloss.NewStyle().Foreground(theme.Muted).Render(" [? 帮助]")
	}
	b.WriteString(dimmedStyle.Render(title))
	b.WriteString("\n")

	// 搜索框
	searchLabel := styles.GetCategoryLabelStyle().Render("搜索:")
	var searchBox string
	if m.searchInput.Value() == "" {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render("(按 / 搜索)")
	} else {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render(m.searchInput.Value())
	}
	b.WriteString(dimmedStyle.Render(searchLabel + " " + searchBox))
	b.WriteString("\n")

	// 分类统计栏
	b.WriteString(m.renderDimmedCategoryBar())
	b.WriteString("\n\n")

	// 渲染模态框上方的命令列表
	linesAboveModal := 0
	if m.scanning {
		b.WriteString(dimmedStyle.Render(m.loadingSpinner.View() + " 正在扫描系统命令..."))
	} else if len(m.filtered) == 0 {
		b.WriteString(dimmedStyle.Render("没有找到命令"))
	} else {
		// 计算模态框上方可以显示几行
		linesAboveModal = modalTop - headerLines
		if linesAboveModal < 0 {
			linesAboveModal = 0
		}

		start := m.scroll
		end := start + linesAboveModal
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := start; i < end; i++ {
			cmd := m.filtered[i]
			itemStyle := dimmedStyle

			icon := styles.Icons.External
			if cmd.Type == "builtin" {
				icon = styles.Icons.Builtin
			} else if cmd.Type == "symlink" {
				icon = styles.Icons.Symlink
			}

			favIcon := ""
			if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
				favIcon = "★ "
			}

			path := cmd.Path
			maxPathLen := m.width - 35
			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
			b.WriteString(itemStyle.Width(m.width - 4).Render(item))
			b.WriteString("\n")
		}
	}

	// 2. 使用 ANSI 转义序列移动光标到模态框位置
	currentLine := headerLines + linesAboveModal
	linesToMoveUp := currentLine - modalTop
	if linesToMoveUp > 0 {
		b.WriteString(cursorMoveUp(linesToMoveUp))
	}

	// 3. 移动到模态框起始列
	if modalLeft > 0 {
		b.WriteString(cursorMoveToBeginning())
		b.WriteString(strings.Repeat(" ", modalLeft))
	}

	// 4. 输出模态框
	b.WriteString(modalView)

	// 5. 移动光标到模态框下方继续渲染
	b.WriteString(cursorMoveToBeginning())
	linesBelowModal := modalDims.Height
	if linesBelowModal > 0 {
		b.WriteString(cursorMoveDown(linesBelowModal))
	}

	// 6. 渲染模态框下方的命令列表
	if m.scanning {
		b.WriteString(dimmedStyle.Render(m.loadingSpinner.View() + " 正在扫描系统命令..."))
	} else if len(m.filtered) == 0 {
		b.WriteString(dimmedStyle.Render("没有找到命令"))
	} else {
		availableLines := m.height - modalTop - modalDims.Height - 2
		if availableLines < 2 {
			availableLines = 2
		}

		start := m.scroll + linesAboveModal
		if start >= len(m.filtered) {
			start = len(m.filtered) - 1
			if start < 0 {
				start = 0
			}
		}

		end := start + availableLines
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := start; i < end; i++ {
			cmd := m.filtered[i]
			itemStyle := dimmedStyle

			icon := styles.Icons.External
			if cmd.Type == "builtin" {
				icon = styles.Icons.Builtin
			} else if cmd.Type == "symlink" {
				icon = styles.Icons.Symlink
			}

			favIcon := ""
			if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
				favIcon = "★ "
			}

			path := cmd.Path
			maxPathLen := m.width - 35
			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
			b.WriteString(itemStyle.Width(m.width - 4).Render(item))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// 底部状态栏
	searchModeStr := m.searchMode.String()
	left := fmt.Sprintf("↓↑:导航  Tab:切换标签  Enter:详情  /:搜索  r:刷新  ?:帮助  Ctrl+T:主题  Ctrl+F:%s模式", searchModeStr)
	right := ""

	if m.searchInput.Value() != "" {
		right = fmt.Sprintf("[%s] 匹配: %d", searchModeStr, len(m.filtered))
	} else if !m.cacheTime.IsZero() {
		right = fmt.Sprintf("缓存: %s", m.cacheTime.Format("15:04:05"))
	}

	if !m.statusTime.IsZero() && time.Since(m.statusTime) < 5*time.Second {
		right = m.statusMsg
	}

	statusBar := styles.GetHelpTextStyle().Width(m.width - 4).Render(left)
	if right != "" {
		statusBar += lipgloss.NewStyle().Foreground(theme.Muted).Render("  " + right)
	}
	b.WriteString(dimmedStyle.Render(statusBar))

	return b.String()
}

// renderStatusBar 渲染状态栏
func (m Model) renderStatusBar() string {
	// 显示当前搜索模式
	searchModeStr := m.searchMode.String()
	left := fmt.Sprintf("↓↑:导航  Tab:切换标签  Enter:详情  /:搜索  r:刷新  ?:帮助  Ctrl+T:主题  Ctrl+F:%s模式", searchModeStr)
	right := ""

	if m.searchInput.Value() != "" {
		right = fmt.Sprintf("[%s] 匹配: %d", searchModeStr, len(m.filtered))
	} else if !m.cacheTime.IsZero() {
		right = fmt.Sprintf("缓存: %s", m.cacheTime.Format("15:04:05"))
	}

	if !m.statusTime.IsZero() && time.Since(m.statusTime) < 5*time.Second {
		right = m.statusMsg
	}

	theme := styles.GetCurrentTheme()
	statusBar := styles.GetHelpTextStyle().Width(m.width - 4).Render(left)
	if right != "" {
		statusBar += lipgloss.NewStyle().Foreground(theme.Muted).Render("  " + right)
	}

	return statusBar
}

// cursorMoveUp moves cursor up by n lines using ANSI escape sequence
func cursorMoveUp(n int) string {
	return fmt.Sprintf("\x1b[%dF", n)
}

// cursorMoveDown moves cursor down by n lines using ANSI escape sequence
func cursorMoveDown(n int) string {
	return fmt.Sprintf("\x1b[%dE", n)
}

// cursorMoveToBeginning moves cursor to beginning of line
func cursorMoveToBeginning() string {
	return "\x1b[G"
}

// renderDetailView 渲染详情视图（模态框浮在暗淡列表上方）
func (m Model) renderDetailView() string {
	if m.selectedCmd == nil {
		return styles.GetErrorStyle().Render("未选择命令")
	}

	// 计算模态框位置（居中）
	dims := calculateModalDimensions(m.width, m.height)
	marginV := (m.height - dims.Height) / 2
	if marginV < 0 {
		marginV = 0
	}
	marginH := (m.width - dims.Width) / 2
	if marginH < 0 {
		marginH = 0
	}

	// 构建模态内容
	cmd := *m.selectedCmd
	var modalContent strings.Builder
	modalContent.WriteString(fmt.Sprintf("%s 命令名: %s\n\n", styles.Icons.Command, cmd.Name))
	modalContent.WriteString(fmt.Sprintf("%s 路径: %s\n\n", styles.Icons.Path, cmd.Path))

	// 文件大小
	size := fmt.Sprintf("%d bytes", cmd.Size)
	if cmd.Size > 1024 {
		size = fmt.Sprintf("%.1f KB", float64(cmd.Size)/1024)
	}
	if cmd.Size > 1024*1024 {
		size = fmt.Sprintf("%.1f MB", float64(cmd.Size)/(1024*1024))
	}
	modalContent.WriteString(fmt.Sprintf("%s 大小: %s\n\n", styles.Icons.Size, size))
	modalContent.WriteString(fmt.Sprintf("%s 权限: %s\n\n", styles.Icons.Mode, cmd.Mode))

	// 类型
	typeLabel := "可执行文件"
	if cmd.Type == "builtin" {
		typeLabel = "Shell 内置命令"
	} else if cmd.Type == "symlink" {
		typeLabel = "符号链接"
	}
	modalContent.WriteString(fmt.Sprintf("%s 类型: %s\n\n", styles.Icons.Type, typeLabel))
	modalContent.WriteString(fmt.Sprintf("%s 来源: %s\n\n", styles.Icons.Directory, cmd.SourceDir))
	modalContent.WriteString(fmt.Sprintf("%s 扫描时间: %s\n\n", styles.Icons.Clock, cmd.ScannedAt.Format("2006-01-02 15:04:05")))
	modalContent.WriteString("提示: 按 Enter 执行命令，Esc 返回")

	// 创建模态框
	modal := createModal(cmd.Name+" 命令详情", modalContent.String(), "按 Enter 执行命令，Esc 返回", dims)

	// 渲染模态框（带边距定位）
	modalView := modal.ViewWithMargins(m.width, m.height)

	// 组合渲染：列表 + 光标移动 + 模态 + 光标移动 + 剩余列表
	return m.renderListWithModal(modalView, dims, marginV, marginH)
}

// renderHelpView 渲染帮助视图（模态框浮在暗淡列表上方）
func (m Model) renderHelpView() string {
	// 计算模态框位置
	dims := calculateModalDimensions(m.width, m.height)
	marginV := (m.height - dims.Height) / 2
	if marginV < 0 {
		marginV = 0
	}

	// 构建模态内容
	var modalContent strings.Builder
	modalContent.WriteString("导航:\n")
	modalContent.WriteString("  j / ↓    向下移动\n")
	modalContent.WriteString("  k / ↑    向上移动\n")
	modalContent.WriteString("  h        返回列表\n")
	modalContent.WriteString("  l / Enter 查看详情\n")
	modalContent.WriteString("  i        聚焦搜索框\n")
	modalContent.WriteString("  q        退出应用\n")
	modalContent.WriteString("  Esc      返回/退出搜索\n\n")
	modalContent.WriteString("搜索:\n")
	modalContent.WriteString("  /         聚焦搜索框\n")
	modalContent.WriteString("  Ctrl+U    清除搜索\n")
	modalContent.WriteString("  Tab       切换标签\n")
	modalContent.WriteString("  1/2/3/4/5 筛选命令\n\n")
	modalContent.WriteString("管理:\n")
	modalContent.WriteString("  m         收藏/取消收藏\n")
	modalContent.WriteString("  5         最近使用\n\n")
	modalContent.WriteString("系统:\n")
	modalContent.WriteString("  r         刷新扫描\n")
	modalContent.WriteString("  ?         显示帮助\n")
	modalContent.WriteString("  Ctrl+T    切换主题\n")
	modalContent.WriteString("  Ctrl+F    切换搜索模式\n")

	// 创建模态框
	modal := createModal("键盘快捷键", modalContent.String(), "按 Esc 或 q 返回", dims)

	// 渲染模态框
	modalView := modal.View()

	// 组合渲染
	return m.renderListWithFloatingModal(modalView, dims, marginV)
}

// renderListWithFloatingModal 渲染列表，模态框浮在中间
//
// 策略：将列表"切开"，模态框放在中间位置
// - 渲染模态框上方的列表内容
// - 渲染模态框
// - 渲染模态框下方的列表内容
func (m Model) renderListWithFloatingModal(modalView string, modalDims ui.ModalDimensions, modalTopMargin int) string {
	var b strings.Builder
	theme := styles.GetCurrentTheme()
	dimmedStyle := styles.GetDimmedItemStyle()

	// 渲染模态框上方的列表内容
	// 标题栏
	title := styles.GetTitleStyle().Render("🔍 Binary Command Finder")
	if m.width > len(title)+20 {
		title += lipgloss.NewStyle().Foreground(theme.Muted).Render(" [? 帮助]")
	}
	b.WriteString(dimmedStyle.Render(title))
	b.WriteString("\n\n")

	// 搜索框
	searchLabel := styles.GetCategoryLabelStyle().Render("搜索:")
	var searchBox string
	if m.searchInput.Value() == "" {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render("(按 / 搜索)")
	} else {
		searchBox = styles.GetSearchBoxStyle().Width(m.width - 20).Render(m.searchInput.Value())
	}
	b.WriteString(dimmedStyle.Render(searchLabel + " " + searchBox))
	b.WriteString("\n\n")

	// 分类统计栏
	b.WriteString(m.renderDimmedCategoryBar())
	b.WriteString("\n\n")

	// 计算模态框上方可以显示的列表行数
	// 模态上方有：标题(1行) + 空行(1行) + 搜索框(1行) + 空行(1行) + 分类栏(1行) + 空行(1行) = 6 行
	listTopOffset := 6
	modalTopLine := modalTopMargin

	// 渲染模态框上方的命令列表
	visibleHeight := m.height - 10
	if visibleHeight < 5 {
		visibleHeight = 5
	}

	if m.scanning {
		b.WriteString(dimmedStyle.Render(m.loadingSpinner.View() + " 正在扫描系统命令..."))
	} else if len(m.filtered) > 0 {
		// 只渲染模态框上方的命令（根据 marginV 调整）
		start := m.scroll
		// 模态框上方最多显示 3-4 行命令
		linesAboveModal := modalTopLine - listTopOffset
		if linesAboveModal > 0 {
			end := start + linesAboveModal
			if end > len(m.filtered) {
				end = len(m.filtered)
			}
			for i := start; i < end; i++ {
				cmd := m.filtered[i]
				itemStyle := dimmedStyle

				// 获取图标
				icon := styles.Icons.External
				if cmd.Type == "builtin" {
					icon = styles.Icons.Builtin
				} else if cmd.Type == "symlink" {
					icon = styles.Icons.Symlink
				}

				// 检查是否已收藏
				favIcon := ""
				if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
					favIcon = "★ "
				}

				// 截断路径
				path := cmd.Path
				maxPathLen := m.width - 35
				if len(path) > maxPathLen {
					path = "..." + path[len(path)-maxPathLen+3:]
				}

				item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
				b.WriteString(itemStyle.Width(m.width - 4).Render(item))
				b.WriteString("\n")
			}
		}
	}

	// 输出模态框
	b.WriteString(modalView)
	b.WriteString("\n")

	// 渲染模态框下方的列表内容
	if m.scanning {
		b.WriteString(dimmedStyle.Render(m.loadingSpinner.View() + " 正在扫描系统命令..."))
	} else if len(m.filtered) == 0 {
		b.WriteString(dimmedStyle.Render("没有找到命令"))
	} else {
		// 渲染模态框下方的命令
		// 模态框下方从 modalTopLine + modalDims.Height 开始
		// 需要从 m.scroll 开始渲染剩余的命令
		visibleHeight := m.height - modalTopLine - modalDims.Height - 2
		if visibleHeight < 3 {
			visibleHeight = 3
		}

		// 从 scroll 开始渲染
		start := m.scroll
		end := start + visibleHeight
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := start; i < end; i++ {
			cmd := m.filtered[i]
			itemStyle := dimmedStyle

			// 获取图标
			icon := styles.Icons.External
			if cmd.Type == "builtin" {
				icon = styles.Icons.Builtin
			} else if cmd.Type == "symlink" {
				icon = styles.Icons.Symlink
			}

			// 检查是否已收藏
			favIcon := ""
			if m.favorites != nil && favorites.Contains(m.favorites, cmd.Path) {
				favIcon = "★ "
			}

			// 截断路径
			path := cmd.Path
			maxPathLen := m.width - 35
			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			item := fmt.Sprintf("%s%s %-20s %s", favIcon, icon, cmd.Name, path)
			b.WriteString(itemStyle.Width(m.width - 4).Render(item))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// 底部状态栏
	searchModeStr := m.searchMode.String()
	left := fmt.Sprintf("↓↑:导航  Tab:切换标签  Enter:详情  /:搜索  r:刷新  ?:帮助  Ctrl+T:主题  Ctrl+F:%s模式", searchModeStr)
	right := ""

	if m.searchInput.Value() != "" {
		right = fmt.Sprintf("[%s] 匹配: %d", searchModeStr, len(m.filtered))
	} else if !m.cacheTime.IsZero() {
		right = fmt.Sprintf("缓存: %s", m.cacheTime.Format("15:04:05"))
	}

	if !m.statusTime.IsZero() && time.Since(m.statusTime) < 5*time.Second {
		right = m.statusMsg
	}

	statusBar := styles.GetHelpTextStyle().Width(m.width - 4).Render(left)
	if right != "" {
		statusBar += lipgloss.NewStyle().Foreground(theme.Muted).Render("  " + right)
	}
	b.WriteString(dimmedStyle.Render(statusBar))

	return b.String()
}
