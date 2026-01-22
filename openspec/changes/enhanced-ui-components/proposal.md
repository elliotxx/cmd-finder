# 提案：Bubble Tea UI 组件全面增强

**变更 ID**: enhanced-ui-components
**创建日期**: 2025-01-22
**状态**: 待审批

## 概述

当前 cmdfinder 项目使用基础的 Lip Gloss 样式手动构建 UI，包括手动实现的搜索框、手动 spinner 动画、手动列表渲染等。通过集成 Bubble Tea 官方 bubbles 组件库和其他增强组件，可以显著提升用户体验和代码可维护性。

## 背景与动机

### 当前实现痛点

1. **搜索框体验差**
   - 手动实现文本输入，缺乏光标移动、选择、粘贴等原生编辑功能
   - 无法处理 `Ctrl+A`、`Ctrl+K` 等标准快捷键
   - 代码冗长，维护困难

2. **加载动画单一**
   - 手动实现 spinner，样式有限
   - 缺乏脉冲、渐变等现代动画效果

3. **详情视图简陋**
   - 手动格式化的信息展示
   - 缺乏表格对齐、自适应列宽等特性

4. **滚动反馈缺失**
   - 无可视化滚动条
   - 用户难以判断列表位置

5. **扫描过程无反馈**
   - 扫描大型 PATH 时无进度指示
   - 用户无法感知扫描进度

### 预期收益

| 改进项 | 当前状态 | 改进后 |
|--------|----------|--------|
| 搜索编辑 | 基础文本拼接 | 完整文本编辑（光标、选择、粘贴） |
| 加载动画 | 手动 spinner（10 帧） | 内置 20+ 样式，支持脉冲效果 |
| 详情展示 | 手动格式化 | 自动表格布局，对齐显示 |
| 滚动反馈 | 无 | 可视化滚动条，位置指示 |
| 扫描进度 | 无 | 进度条显示百分比 |
| 代码量 | ~1150 行 | 减少约 30% |

## 提议方案

### 1. 集成 textinput 组件

**用途**: 替换手动搜索框

```go
import "github.com/charmbracelet/bubbles/textinput"

type Model struct {
    searchInput textinput.Model
    // ...
}
```

**功能特性**:
- 光标移动（左/右/Home/End）
- 文本选择（Shift+方向键）
- 粘贴支持（Ctrl+V）
- 撤销/重做（Ctrl+Z/Y）
- 清除全部（Ctrl+U）

### 2. 集成 spinner 组件

**用途**: 替换手动扫描动画

```go
import "github.com/charmbracelet/bubbles/spinner"
```

**样式选择**: `spinner.Dot`，支持脉冲效果

### 3. 集成 progress 组件

**用途**: 扫描进度显示

```go
import "github.com/charmbracelet/bubbles/progress"
```

**功能**: 扫描时显示进度条，完成后淡出

### 4. 集成 table 组件

**用途**: 详情视图信息展示

```go
import "github.com/charmbracelet/bubbles/table"
```

**特性**:
- 自动列宽计算
- 对齐方式控制
- 行选择高亮

### 5. 集成 scrollbar 组件

**用途**: 列表滚动指示

```go
import "github.com/charmbracelet/bubbles/scrollbar"
```

**特性**:
- 右侧滚动轨道
- 当前位置指示
- 鼠标滚轮支持

## 架构影响

### 模块变更

| 文件 | 变更类型 | 说明 |
|------|----------|------|
| `app.go` | 修改 | 移除手动输入逻辑，集成组件 |
| `styles.go` | 修改 | 简化样式，适配组件主题 |
| `main.go` | 无变更 | - |

### 依赖变更

```go
require (
    github.com/charmbracelet/bubbletea v1.3.0
    github.com/charmbracelet/lipgloss v1.0.0
    github.com/charmbracelet/bubbles v0.18.0  // 新增
)
```

## 风险与缓解

| 风险 | 可能性 | 影响 | 缓解措施 |
|------|--------|------|----------|
| 主题样式不兼容 | 低 | 中 | 适配器模式，封装主题映射 |
| 键盘快捷键冲突 | 中 | 低 | 保留现有快捷键，组件使用默认 |
| 性能下降 | 低 | 低 | 组件经过优化，内存占用可控 |

## 验收标准

1. 搜索框支持完整文本编辑
2. 扫描动画平滑，支持脉冲效果
3. 扫描时显示进度条
4. 详情视图使用表格对齐
5. 列表显示滚动条
6. 现有快捷键保持兼容
7. 主题切换正常工作

## 相关变更

- 基于现有 `theme-support` 规格
- 扩展 `fuzzy-search` 的搜索体验
