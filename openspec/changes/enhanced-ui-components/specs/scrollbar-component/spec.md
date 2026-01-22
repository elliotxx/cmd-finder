# Spec: 滚动条组件

**能力 ID**: scrollbar-component
**变更**: enhanced-ui-components

## ADDED Requirements

### Requirement: R1 - 滚动条模型创建

滚动条**SHALL**使用集成的 scrollbar 组件，在应用启动时正确初始化。

#### Scenario: 应用启动时初始化滚动条

- **Given**: 应用启动
- **When**: 创建 Model
- **Then**: `listScrollbar` 组件初始化
- **And**: 初始位置为 0
- **And**: 初始可见性为隐藏（列表为空时）

#### Scenario: 配置滚动条基础样式

- **Given**: 滚动条组件已初始化
- **When**: 设置基础样式
- **Then**: 轨道使用 `Muted` 颜色
- **And**: 滑块使用 `Highlight` 颜色
- **And**: 宽度设置为 1 字符

### Requirement: R2 - 滚动位置计算

滚动条**SHALL**根据光标位置和列表长度计算滚动位置。

#### Scenario: 计算当前滚动位置

- **Given**: 命令列表已加载
- **When**: 光标位置变化
- **Then**: 滚动位置 = 光标位置 / 总项目数
- **And**: 范围 0.0 到 1.0

#### Scenario: 计算可视区域比例

- **Given**: 列表高度变化
- **When**: 窗口大小变化
- **Then**: 可视比例 = 可视高度 / 总高度
- **And**: 滑块高度按比例调整

#### Scenario: 滚动位置边界处理

- **Given**: 滚动位置计算结果
- **When**: 位置 < 0
- **Then**: 设置为 0
- **And**: 滑块在顶部

#### Scenario: 滚动位置边界处理（底部）

- **Given**: 滚动位置计算结果
- **When**: 位置 > 1.0
- **Then**: 设置为 1.0
- **And**: 滑块在底部

### Requirement: R3 - 滚动条显示

滚动条**SHALL**在列表超出可视区域时显示，正确指示当前滚动位置。

#### Scenario: 列表高度超过可视区域时显示滚动条

- **Given**: 列表项目数量 > 0
- **When**: 渲染列表视图
- **Then**: 如果 totalHeight > visibleHeight，显示滚动条
- **And**: 滚动条显示在列表区域右侧

#### Scenario: 列表可完全显示时隐藏滚动条

- **Given**: 列表项目数量较少
- **When**: 渲染列表视图
- **Then**: 如果 totalHeight <= visibleHeight，隐藏滚动条

#### Scenario: 渲染滚动条轨道

- **Given**: 滚动条需要显示
- **When**: 渲染
- **Then**: 绘制垂直轨道线
- **And**: 颜色使用 `Muted`

#### Scenario: 渲染滚动条滑块

- **Given**: 滚动条需要显示
- **When**: 渲染
- **Then**: 在轨道上绘制滑块
- **And**: 滑块位置和大小基于当前滚动状态
- **And**: 滑块颜色使用 `Highlight`

### Requirement: R4 - 键盘交互

滚动条**SHALL**响应键盘导航事件，同步更新滑块位置。

#### Scenario: 向下滚动

- **Given**: 在列表视图
- **When**: 用户按 `j` 或 `↓`
- **Then**: 光标向下移动
- **And**: 滚动位置相应更新
- **And**: 滑块移动到新位置

#### Scenario: 向上滚动

- **Given**: 在列表视图
- **When**: 用户按 `k` 或 `↑`
- **Then**: 光标向上移动
- **And**: 滚动位置相应更新
- **And**: 滑块移动到新位置

#### Scenario: 页面滚动

- **Given**: 在列表视图
- **When**: 用户按 `PageDown`
- **Then**: 光标向下移动一页
- **And**: 滚动位置更新

#### Scenario: 页面滚动

- **Given**: 在列表视图
- **When**: 用户按 `PageUp`
- **Then**: 光标向上移动一页
- **And**: 滚动位置更新

#### Scenario: 跳转到首项

- **Given**: 在列表视图
- **When**: 用户按 `gg`
- **Then**: 光标跳转到第一项
- **And**: 滚动位置设置为 0

#### Scenario: 跳转到末项

- **Given**: 在列表视图
- **When**: 用户按 `G`
- **Then**: 光标跳转到最后一项
- **And**: 滚动位置设置为 1.0

### Requirement: R5 - 主题适配

滚动条**SHALL**适配当前主题的颜色，在亮色和暗色主题下正确显示。

#### Scenario: 亮色主题滚动条

- **Given**: 当前为亮色主题
- **When**: 滚动条渲染
- **Then**: 轨道颜色使用 `Muted` (#888888)
- **And**: 滑块颜色使用 `Highlight` (#0066CC)

#### Scenario: 暗色主题滚动条

- **Given**: 当前为暗色主题
- **When**: 滚动条渲染
- **Then**: 轨道颜色使用 `Muted` (#777777)
- **And**: 滑块颜色使用 `Highlight` (#4DA6FF)

### Requirement: R6 - 鼠标支持（可选）

滚动条**SHALL**支持鼠标点击轨道跳转位置，拖动滑块调整滚动位置。

#### Scenario: 点击轨道跳转到位置

- **Given**: 滚动条可见
- **When**: 用户点击轨道
- **Then**: 光标跳转到点击位置对应的项目

#### Scenario: 拖动滑块

- **Given**: 滚动条可见
- **When**: 用户拖动滑块
- **Then**: 滚动位置随拖动更新
- **And**: 光标跟随滚动位置

## 相关能力

- `search-input`: 搜索结果变化时更新滚动位置
- `fuzzy-search`: 模糊搜索结果变化时更新滚动条
