# 设计文档：UI 组件集成架构

**变更 ID**: enhanced-ui-components
**文档版本**: 1.0

## 设计决策

### 1. 主题适配策略

**决策**: 采用适配器模式封装主题

**原因**:
- bubbles 组件使用自己的颜色类型
- 现有项目使用 `Theme` 结构体
- 需要保持主题切换功能兼容

**实现**:

```go
// theme_adapter.go
type ThemeAdapter struct{}

func (t ThemeAdapter) Color(c lipgloss.Color) termenv.Color {
    return termenv.Color(c.String())
}

// 为各组件提供样式工厂函数
func NewTextInputStyle() textinput.Style {
    theme := styles.GetCurrentTheme()
    return textinput.Style{
        Cursor:          theme.Accent,
        Prompt:          theme.Muted,
        Text:            theme.Foreground,
        Placeholder:     theme.Muted,
    }
}
```

### 2. 组件初始化时机

**决策**: 延迟初始化，按需创建

**原因**:
- 减少启动时内存占用
- 窗口尺寸确定后再初始化

**实现**:

```go
func (m Model) Init() tea.Cmd {
    return tea.Batch(
        tea.EnterAltScreen,
        m.loadCacheOrScan(),
        m.initSpinner(),
    )
}

func (m *Model) ensureTextInput() {
    if m.searchInput == nil {
        ti := textinput.New()
        ti.Placeholder = "搜索命令..."
        ti.Focus()
        m.searchInput = &ti
    }
}
```

### 3. 键盘事件处理

**决策**: 组件处理组件事件，应用处理全局事件

**原因**:
- 组件内部快捷键由组件处理
- 应用级快捷键（如 Tab 切换）由应用处理

**实现**:

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        // 应用级快捷键优先处理
        if keymap.Esc.Match(msg) {
            // ...
        }
    }

    // 组件级事件
    var cmd tea.Cmd
    m.searchInput, cmd = m.searchInput.Update(msg)
    return m, cmd
}
```

### 4. 样式继承链

**决策**: 组件样式继承应用主题

```
应用主题 → 组件基础样式 → 组件实例样式
```

**示例**:

```go
// 搜索框样式
searchStyle := lipgloss.NewStyle().
    Background(theme.SelectedBg).
    Foreground(theme.Foreground).
    Padding(0, 1)

// 传递给 textinput
ti := textinput.New()
ti.PromptStyle = searchStyle
ti.TextStyle = searchStyle
```

### 5. 进度条显示策略

**决策**: 扫描时显示，完成后 2 秒淡出

**原因**:
- 避免干扰主要视图
- 提供操作反馈

**实现**:

```go
type ScanProgress struct {
    progress  progress.Model
    visible   bool
    fadeTimer int
}

func (m *Model) updateProgress() {
    if m.scanning {
        m.progress.SetPercent(calculateProgress())
        m.visible = true
        m.fadeTimer = 60 // 2 秒 (30fps)
    } else if m.fadeTimer > 0 {
        m.fadeTimer--
        if m.fadeTimer == 0 {
            m.visible = false
        }
    }
}
```

## 组件集成顺序

```
1. textinput (基础输入)
   ↓
2. spinner (加载动画)
   ↓
3. progress (进度条)
   ↓
4. table (详情视图)
   ↓
5. scrollbar (滚动条)
```

**理由**: 从核心功能到增强功能，渐进式集成。

## 性能考虑

| 组件 | 内存影响 | 渲染开销 |
|------|----------|----------|
| textinput | ~2KB | 低 |
| spinner | ~1KB | 中（动画） |
| progress | ~1KB | 低 |
| table | ~5KB | 中 |
| scrollbar | ~1KB | 低 |

**优化措施**:
- 延迟初始化
- 事件驱动渲染
- 减少不必要的重绘
