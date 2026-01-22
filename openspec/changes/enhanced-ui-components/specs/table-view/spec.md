# Spec: 表格视图组件

**能力 ID**: table-view
**变更**: enhanced-ui-components

## ADDED Requirements

### Requirement: R1 - 表格模型创建

详情视图**SHALL**使用集成的 table 组件，在应用启动时正确初始化。

#### Scenario: 应用启动时初始化详情表格

- **Given**: 应用启动
- **When**: 创建 Model
- **Then**: `detailTable` 组件初始化
- **And**: 列定义为空（按需设置）

#### Scenario: 配置表格基础样式

- **Given**: 表格组件已初始化
- **When**: 设置基础样式
- **Then**: 使用当前主题的 `Foreground` 作为文字颜色
- **And**: 使用 `Border` 作为边框颜色
- **And**: 行高设置为 1

### Requirement: R2 - 列定义

表格**SHALL**定义清晰的列结构，属性列固定宽度，值列自适应。

#### Scenario: 定义命令详情列

- **Given**: 进入详情视图
- **When**: 渲染命令详情
- **Then**: 创建包含以下列的表格:
  | 列名 | 宽度比例 | 对齐 |
  |------|----------|------|
  | 属性 | 15% | 左 |
  | 值 | 85% | 左 |

#### Scenario: 列宽自适应

- **Given**: 表格列已定义
- **When**: 窗口宽度变化
- **Then**: 列宽按比例自动调整
- **And**: 内容不溢出

### Requirement: R3 - 详情数据渲染

表格**SHALL**以对齐格式渲染命令的所有详情信息。

#### Scenario: 渲染命令名行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第一行显示: "命令名  <命令名称>"

#### Scenario: 渲染路径行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第二行显示: "路径    <命令路径>"

#### Scenario: 渲染文件大小行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第三行显示: "大小    <格式化大小>"
- **And**: 自动转换 B/KB/MB

#### Scenario: 渲染权限行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第四行显示: "权限    <权限字符串>"

#### Scenario: 渲染类型行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第五行显示: "类型    <类型描述>"

#### Scenario: 渲染来源行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第六行显示: "来源    <来源目录>"

#### Scenario: 渲染扫描时间行

- **Given**: 选择了命令
- **When**: 渲染表格
- **Then**: 第七行显示: "扫描时间 <时间戳>"

### Requirement: R4 - 主题适配

表格**SHALL**适配当前主题的边框和背景色，在亮色和暗色主题下正确显示。

#### Scenario: 亮色主题表格

- **Given**: 当前为亮色主题
- **When**: 表格渲染
- **Then**: 边框颜色使用 `Border` (#CCCCCC)
- **And**: 行交替背景色使用浅灰

#### Scenario: 暗色主题表格

- **Given**: 当前为暗色主题
- **When**: 表格渲染
- **Then**: 边框颜色使用 `Border` (#444444)
- **And**: 行交替背景色使用中灰

### Requirement: R5 - 键盘导航

表格**SHALL**支持键盘导航，用户可以通过快捷键返回列表或执行操作。

#### Scenario: 详情视图下的返回

- **Given**: 在详情视图
- **When**: 用户按 `h` 或 `Esc`
- **Then**: 返回列表视图
- **And**: 表格状态重置

#### Scenario: 详情视图下的执行

- **Given**: 在详情视图
- **When**: 用户按 `Enter`
- **Then**: 复制命令路径到剪贴板
- **And**: 显示确认消息

## 相关能力

- `theme-support`: 主题切换影响表格样式
