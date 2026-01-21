# PRD: 暗色/浅色主题支持

## 简介

为 cmdfinder TUI 应用添加暗色主题和浅色主题支持，默认使用浅色主题，用户可通过快捷键手动切换主题。主题偏好应持久化保存。

## 目标

- 添加暗色主题（dark）和浅色主题（light）两种主题
- 默认使用浅色主题
- 支持手动切换主题（通过快捷键）
- 主题偏好持久化存储（重启后保持用户选择的主题）
- 使用 TUI 测试框架验证主题切换功能
- 确保现有 vim 操作不受影响

## 用户故事

### US-001: 定义主题颜色变量
**描述:** 作为开发者，我需要定义暗色和浅色主题的颜色变量，以便在整个应用中统一使用。

**验收标准:**
- [ ] 在 `internal/styles/styles.go` 中定义 `Theme` 结构体，包含前景色、背景色、选择色、高亮色等
- [ ] 定义 `LightTheme` 和 `DarkTheme` 两个主题常量
- [ ] 新增 `GetCurrentTheme()` 和 `ToggleTheme()` 函数
- [ ] `go vet ./...` 通过
- [ ] 运行 `go test ./...` 确保无回归

### US-002: 更新所有 UI 组件样式
**描述:** 作为开发者，我需要将所有 UI 组件更新为使用主题颜色变量，使界面能正确响应主题切换。

**验收标准:**
- [ ] 命令列表使用主题背景色和前景色
- [ ] 选中项使用主题选择色
- [ ] 搜索框样式适配主题
- [ ] 帮助页面样式适配主题
- [ ] 状态栏样式适配主题
- [ ] `go vet ./...` 通过
- [ ] 运行 `go test ./...` 确保无回归

### US-003: 添加主题切换快捷键
**描述:** 作为用户，我想通过快捷键切换主题，以便根据使用环境选择合适的界面风格。

**验收标准:**
- [ ] 添加 `Ctrl+T` 快捷键用于切换主题
- [ ] 在帮助页面（`?`）中显示主题切换快捷键说明
- [ ] 切换主题后立即生效，无需重启
- [ ] 主题切换时界面颜色平滑过渡（无文字提示）
- [ ] `go vet ./...` 通过

### US-004: 持久化主题偏好
**描述:** 作为用户，我希望应用记住我的主题选择，下次启动时自动使用上次选择的主题。

**验收标准:**
- [ ] 在 `internal/cache/cache.go` 中添加主题偏好存储
- [ ] 应用退出时保存当前主题
- [ ] 应用启动时加载上次保存的主题
- [ ] 默认主题为浅色主题
- [ ] `go vet ./...` 通过
- [ ] 运行 `go test ./...` 确保无回归

### US-005: TUI 测试框架验证主题切换
**描述:** 作为开发者，我需要使用 TUI 测试框架验证主题切换功能，确保功能正常工作。

**验收标准:**
- [ ] 编写测试用例验证浅色主题默认生效
- [ ] 编写测试用例验证 `Ctrl+T` 切换到暗色主题
- [ ] 编写测试用例验证再次切换回浅色主题
- [ ] 编写测试用例验证主题偏好持久化
- [ ] 编写测试用例验证 vim 操作在两种主题下均可用
- [ ] 所有测试用例通过

### US-006: 验证 vim 操作兼容性
**描述:** 作为用户，我希望在主题切换后所有 vim 操作仍然正常工作。

**验收标准:**
- [ ] `j`/`↓` 在暗色主题下正常选中下一项
- [ ] `k`/`↑` 在暗色主题下正常选中上一项
- [ ] `/` 在暗色主题下正常聚焦搜索框
- [ ] `Enter` 在暗色主题下正常查看详情
- [ ] `Esc`/`q` 在暗色主题下正常返回/退出
- [ ] `go vet ./...` 通过

## 功能需求

- FR-1: 定义 `Theme` 结构体，包含 `Foreground`, `Background`, `SelectedBg`, `SelectedFg`, `Highlight`, `Accent` 字段
- FR-2: 定义 `LightTheme`（浅色主题）和 `DarkTheme`（暗色主题）常量
- FR-3: 添加 `GetCurrentTheme()` 函数返回当前主题
- FR-4: 添加 `ToggleTheme()` 函数切换主题并返回新主题
- FR-5: 所有 `lipgloss` 样式使用 `GetCurrentTheme()` 获取的颜色
- FR-6: 添加 `Ctrl+T` 快捷键处理器调用 `ToggleTheme()`
- FR-7: 在 `cache.go` 中添加 `Theme` 字段保存主题偏好
- FR-8: 应用启动时从缓存加载主题偏好
- FR-9: 应用退出时保存当前主题到缓存

## 非目标

- 不自动检测 macOS 系统主题
- 不支持自定义主题颜色
- 不添加主题渐变动画效果
- 不修改现有功能的行为（仅添加主题支持）

## 设计考虑

### 主题结构示例
```go
type Theme struct {
    Name        string
    Foreground  lipgloss.Color
    Background  lipgloss.Color
    SelectedBg  lipgloss.Color
    SelectedFg  lipgloss.Color
    Highlight   lipgloss.Color
    Accent      lipgloss.Color
    Border      lipgloss.Color
    Description string
}
```

### 颜色方案

**浅色主题 (LightTheme):**
- Background: `#FFFFFF` (纯白)
- Foreground: `#1A1A1A` (深灰)
- SelectedBg: `#E8E8E8` (浅灰)
- SelectedFg: `#000000` (黑)
- Highlight: `#0066CC` (蓝色)
- Accent: `#FF6B6B` (珊瑚红)
- Border: `#CCCCCC` (灰色)

**暗色主题 (DarkTheme):**
- Background: `#1E1E1E` (深灰)
- Foreground: `#E0E0E0` (浅灰白)
- SelectedBg: `#333333` (中灰)
- SelectedFg: `#FFFFFF` (白)
- Highlight: `#4DA6FF` (亮蓝)
- Accent: `#FF8A8A` (浅红)
- Border: `#444444` (深灰)

## 技术考虑

- 使用 `lipgloss` 的 `Style` 全局样式或 `Model` 结构体传递主题
- 缓存结构体中添加 `Theme` 字段（字符串：`"light"` 或 `"dark"`）
- 快捷键映射中添加 `Ctrl+T` 处理
- 测试框架建议：使用 `go-test` 结合 Bubble Tea 的测试模式

## 成功指标

- 主题切换响应时间 < 100ms
- 两种主题下所有 UI 元素清晰可见
- 所有测试用例通过
- 现有功能无回归

## 待解决问题

- [x] 是否需要在界面底部显示当前主题状态提示？ → **不需要**
- [x] 测试框架选择哪个具体库？ → **go-test + Bubble Tea 内置**
