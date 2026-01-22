<!-- OPENSPEC:START -->
# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always open `@/openspec/AGENTS.md` when the request:
- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:
- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

Keep this managed block so 'openspec update' can refresh the instructions.

<!-- OPENSPEC:END -->

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

cmdfinder 是一个 macOS 终端 TUI 应用，用于搜索和显示系统 PATH 中已安装的二进制命令。使用 Bubble Tea 框架和 Lip Gloss 样式引擎构建。

## 开发原则

- **优先使用 Bubble Tea + Lip Gloss 框架**：构建命令行工具时，应尽可能使用 Bubble Tea 框架配合 Lip Gloss 样式引擎，而非其他 TUI 库或直接使用 ncurses

## 常用命令

```bash
# 构建二进制到 bin/cmdfinder
go build -o bin/cmdfinder

# 直接运行
go run .

# 运行所有测试
go test ./...

# 运行单个测试
go test -run TestName ./...

# 静态分析
go vet ./...

# 依赖管理
go mod tidy
```

## 架构

```
main.go           # 程序入口，创建 Bubble Tea Program
└── internal/
    ├── cmdfinder/app.go    # 主应用逻辑 (Model, View, Controller)
    ├── scanner/scanner.go  # PATH 扫描和命令检测
    ├── cache/cache.go      # JSON 缓存 (24h TTL, ~/.cmdfinder/cache.json)
    ├── styles/styles.go    # Lip Gloss 样式和图标
    ├── fuzzy/fuzzy.go      # 模糊搜索算法
    ├── favorites/favorites.go  # 收藏夹管理 (~/.cmdfinder/favorites.json)
    ├── recent/recent.go    # 最近使用记录 (~/.cmdfinder/recent.json)
    └── ui/components.go    # UI 组件适配器 (textinput, spinner, progress, table, scrollbar)
```

**核心类型：**
- `View` (app.go:17): 视图状态 - `ViewListView`, `ViewDetailView`, `ViewHelpView`
- `Filter` (app.go:26): 过滤类型 - `FilterAll`, `FilterExternal`, `FilterBuiltin`, `FilterFavorites`, `FilterRecent`
- `Model` (app.go:35): 主状态模型，包含命令列表、UI 状态、扫描状态
- `SearchMode`: 搜索模式 - `SearchExact`, `SearchFuzzy`
- `ThemeMode`: 主题模式 - `ThemeLight`, `ThemeDark`

**数据流：**
1. 启动时优先加载缓存 (cache.go:54)，若不存在或过期则执行扫描
2. 扫描并发遍历 PATH 目录 (scanner.go:56)，信号量限制并发数为 10
3. 命令分三类：`executable`, `symlink`, `builtin` (scanner.go:20)
4. 收藏夹数据存储在 `~/.cmdfinder/favorites.json`
5. 最近使用记录存储在 `~/.cmdfinder/recent.json`

## 键盘快捷键

**导航：**
- `j`/`↓`: 向下移动
- `k`/`↑`: 向上移动
- `Enter`/`l`: 查看详情（记录到最近使用）
- `Esc`/`q`: 返回/退出

**搜索与过滤：**
- `/`: 聚焦搜索框
- `Ctrl+U`: 清除搜索
- `Tab`: 正向循环切换过滤器（全部→外部→内置→收藏→最近→全部）
- `Shift+Tab`: 反向循环切换过滤器（全部→最近→收藏→内置→外部→全部）
- `1`/`2`/`3`/`4`/`5`: 直接切换过滤器（全部/外部/内置/收藏/最近）

**命令管理：**
- `m`: 收藏/取消收藏当前命令

**系统：**
- `r`: 刷新扫描
- `?`: 显示帮助
- `Ctrl+T`: 切换主题（暗色/亮色）
- `Ctrl+F`: 切换搜索模式（精确/模糊）
