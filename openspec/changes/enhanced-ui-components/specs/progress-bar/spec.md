# Spec: 扫描进度条

**能力 ID**: progress-bar
**变更**: enhanced-ui-components

## ADDED Requirements

### Requirement: R1 - 进度条模型创建

进度条**SHALL**使用集成的 progress 组件，在应用启动时正确初始化。

#### Scenario: 应用启动时初始化进度条

- **Given**: 应用启动
- **When**: 创建 Model
- **Then**: `scanProgress` 组件初始化
- **And**: 初始值为 0%
- **And**: 初始状态为隐藏

#### Scenario: 配置进度条样式

- **Given**: 进度条组件已初始化
- **When**: 设置样式
- **Then**: 使用当前主题的 `Accent` 颜色
- **And**: 宽度设置为窗口宽度的 60%
- **And**: 圆角设置为 4px

### Requirement: R2 - 进度计算

扫描器**SHALL**计算并报告扫描进度，范围从 0% 到 100%。

#### Scenario: 计算扫描目录进度

- **Given**: 扫描开始
- **When**: 扫描器遍历 PATH 目录
- **Then**: 进度 = 已扫描目录数 / 总目录数
- **And**: 进度值范围 0.0 到 1.0

#### Scenario: 计算扫描命令进度

- **Given**: 扫描目录已完成
- **When**: 扫描器处理目录中的文件
- **Then**: 进度 = (已处理文件数 / 目录总文件数) * 0.5 + 0.5
- **And**: 最终进度达到 100%

#### Scenario: 进度更新频率

- **Given**: 扫描正在进行
- **When**: 每扫描 10 个目录或 100 个文件
- **Then**: 进度条更新显示
- **And**: 不影响扫描性能

### Requirement: R3 - 进度显示

进度条**SHALL**在扫描期间显示，显示当前百分比，完成后淡出。

#### Scenario: 扫描期间显示进度条

- **Given**: 扫描正在进行
- **When**: 进度值更新
- **Then**: 进度条显示在命令列表区域上方
- **And**: 显示进度百分比文本

#### Scenario: 显示进度百分比

- **Given**: 进度条组件已显示
- **When**: 渲染进度条
- **Then**: 显示 "XX%" 格式的百分比

#### Scenario: 进度完成时显示完成状态

- **Given**: 扫描完成
- **When**: 进度达到 100%
- **Then**: 进度条短暂显示 100% 绿色
- **And**: 2 秒后自动淡出

### Requirement: R4 - 主题适配

进度条**SHALL**适配当前主题的强调色，在亮色和暗色主题下正确显示。

#### Scenario: 亮色主题进度条

- **Given**: 当前为亮色主题
- **When**: 进度条渲染
- **Then**: 进度条填充色使用 `Accent` (#FF6B6B)
- **And**: 背景色使用浅灰色

#### Scenario: 暗色主题进度条

- **Given**: 当前为暗色主题
- **When**: 进度条渲染
- **Then**: 进度条填充色使用 `Accent` (#FF8A8A)
- **And**: 背景色使用深灰色

### Requirement: R5 - 淡出效果

进度条**SHALL**在扫描完成后自动淡出，淡出期间不影响用户操作。

#### Scenario: 扫描完成后的淡出

- **Given**: 扫描完成
- **When**: 2 秒后
- **Then**: 进度条开始淡出
- **And**: 淡出过程持续 1 秒
- **And**: 淡出完成后进度条隐藏

#### Scenario: 用户在淡出期间按快捷键

- **Given**: 进度条正在淡出
- **When**: 用户按任意键
- **Then**: 进度条立即隐藏
- **And**: 不影响快捷键处理

## 相关能力

- `spinner-component`: 进度条与动画可同时或二选一显示
- `scanner`: 进度计算依赖扫描器状态
