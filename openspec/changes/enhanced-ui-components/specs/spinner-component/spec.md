# Spec: 加载动画组件

**能力 ID**: spinner-component
**变更**: enhanced-ui-components

## ADDED Requirements

### Requirement: R1 - Spinner 组件初始化

加载动画**SHALL**使用集成的 spinner 组件，在应用启动时正确初始化。

#### Scenario: 应用启动时初始化加载动画

- **Given**: 应用启动
- **When**: 创建 Model
- **Then**: `loadingSpinner` 组件使用 `spinner.Dot` 样式初始化
- **And**: 动画帧率设置为 30fps

#### Scenario: 配置脉冲效果

- **Given**: spinner 组件已初始化
- **When**: 设置动画参数
- **Then**: 使用 Dot 样式的脉冲变体
- **And**: 动画过渡平滑无跳变

### Requirement: R2 - 扫描状态显示

spinner**SHALL**在扫描开始时显示，扫描完成时淡出，扫描出错时显示错误状态。

#### Scenario: 开始扫描时显示动画

- **Given**: 用户按 `r` 触发刷新
- **When**: 扫描开始
- **Then**: 加载动画立即显示
- **And**: 动画在命令列表区域持续播放

#### Scenario: 扫描完成时隐藏动画

- **Given**: 扫描正在进行，动画正在显示
- **When**: 扫描完成
- **Then**: 动画在 500ms 内淡出
- **And**: 动画消失后显示命令列表

#### Scenario: 扫描出错时显示错误状态

- **Given**: 扫描正在进行
- **When**: 扫描遇到错误
- **Then**: 动画停止
- **And**: 显示错误状态消息

### Requirement: R3 - 主题适配

spinner 组件**SHALL**适配当前主题的高亮颜色，在亮色和暗色主题下正确显示。

#### Scenario: 亮色主题下的动画颜色

- **Given**: 当前为亮色主题
- **When**: 加载动画渲染
- **Then**: 动画颜色使用 `Highlight` (#0066CC)

#### Scenario: 暗色主题下的动画颜色

- **Given**: 当前为暗色主题
- **When**: 加载动画渲染
- **Then**: 动画颜色使用 `Highlight` (#4DA6FF)

### Requirement: R4 - 动画性能

加载动画**SHALL**不影响用户输入响应，支持在低性能终端下降级运行。

#### Scenario: 动画不影响输入响应

- **Given**: 加载动画正在播放
- **When**: 用户输入搜索内容
- **Then**: 输入响应时间 < 50ms
- **And**: 动画继续流畅播放

#### Scenario: 动画在低性能模式下仍可运行

- **Given**: 终端不支持高频刷新
- **When**: 加载动画播放
- **Then**: 动画降级到 10fps
- **And**: 仍可正常显示

## 相关能力

- `search-input`: 搜索可在扫描期间继续使用
