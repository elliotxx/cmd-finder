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