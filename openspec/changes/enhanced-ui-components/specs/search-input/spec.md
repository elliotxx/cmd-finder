# Spec: 增强文本输入

**能力 ID**: search-input
**变更**: enhanced-ui-components

## ADDED Requirements

### Requirement: R1 - 文本输入模型集成

用户**SHALL**能够使用集成的 textinput 组件进行文本输入，支持光标移动和编辑操作。

#### Scenario: 应用启动时初始化搜索框

- **Given**: 应用启动
- **When**: 创建 Model
- **Then**: `searchInput` 组件使用默认配置初始化
- **And**: 占位符显示 "搜索命令..."
- **And**: 输入框自动获得焦点

#### Scenario: 窗口尺寸变化时调整输入框宽度

- **Given**: 搜索框已初始化
- **When**: 收到 `WindowSizeMsg`
- **Then**: 输入框宽度自动调整到窗口宽度

### Requirement: R2 - 基础文本编辑

用户**SHALL**能够在搜索框中进行基础的文本编辑操作，包括字符输入和光标移动。

#### Scenario: 用户输入字符

- **Given**: 搜索框已聚焦
- **When**: 用户输入字符
- **Then**: 字符立即显示在输入框
- **And**: 搜索结果实时过滤

#### Scenario: 用户使用左/右箭头移动光标

- **Given**: 搜索框有文本内容
- **When**: 用户按左/右箭头
- **Then**: 光标向左/向右移动一个字符

#### Scenario: 用户按 Home 跳转到行首

- **Given**: 搜索框有文本内容
- **When**: 用户按 Home
- **Then**: 光标跳转到文本开头

#### Scenario: 用户按 End 跳转到行尾

- **Given**: 搜索框有文本内容
- **When**: 用户按 End
- **Then**: 光标跳转到文本末尾

### Requirement: R3 - 快捷键支持

搜索框**SHALL**支持常用的文本编辑快捷键，如 Ctrl+U 清除、/ 聚焦等。

#### Scenario: 用户按 Ctrl+U 清除搜索

- **Given**: 搜索框有文本内容
- **When**: 用户按 `Ctrl+U`
- **Then**: 搜索框内容被清除
- **And**: 搜索结果显示全部命令

#### Scenario: 用户按 / 聚焦搜索框

- **Given**: 搜索框未聚焦
- **When**: 用户按 `/`
- **Then**: 搜索框获得焦点
- **And**: 光标显示在当前文本末尾

#### Scenario: 用户按 Esc 取消搜索

- **Given**: 搜索框已聚焦
- **When**: 用户按 Esc
- **Then**: 搜索框失去焦点
- **And**: 搜索内容保留
- **And**: 视图返回导航模式

### Requirement: R4 - 主题适配

textinput 组件**SHALL**适配当前主题样式，在亮色和暗色主题下正确显示。

#### Scenario: 切换到暗色主题

- **Given**: 当前为亮色主题
- **When**: 用户按 `Ctrl+T`
- **Then**: 搜索框前景色变为浅灰色
- **And**: 搜索框背景色变为深灰色

#### Scenario: 切换到亮色主题

- **Given**: 当前为暗色主题
- **When**: 用户按 `Ctrl+T`
- **Then**: 搜索框前景色变为深灰色
- **And**: 搜索框背景色变为白色

## 相关能力

- `theme-support`: 主题切换依赖此规格
- `fuzzy-search`: 文本输入触发模糊搜索
