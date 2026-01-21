# 开发者指南

## 常用命令

### 构建与运行

```bash
# 构建二进制到 bin/cmdfinder
go build -o bin/cmdfinder

# 直接运行
go run .

# 交叉编译 (macOS ARM64)
GOOS=darwin GOARCH=arm64 go build -o bin/cmdfinder-darwin-arm64

# 交叉编译 (macOS x86_64)
GOOS=darwin GOARCH=amd64 go build -o bin/cmdfinder-darwin-amd64
```

### 测试

```bash
# 运行所有测试
go test ./...

# 运行单个测试文件
go test -v ./internal/cmdfinder/...

# 运行单个测试用例
go test -run TestNewModel_SearchFocusIsTrueByDefault ./...

# 查看测试覆盖率
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### 代码质量

```bash
# 静态分析
go vet ./...

# 代码格式化
go fmt ./...

# 依赖管理
go mod tidy
```

### 缓存管理

```bash
# 查看缓存位置
~/.cmdfinder/cache.json

# 清除缓存 (解决测试数据污染问题)
rm ~/.cmdfinder/cache.json

# 注意：测试使用独立临时缓存，不会污染真实缓存
```

## 项目结构

```
cmdfinder/
├── main.go              # 程序入口
├── internal/
│   ├── cmdfinder/
│   │   ├── app.go       # 主应用逻辑 (Model, View, Controller)
│   │   └── app_test.go  # 测试用例
│   ├── scanner/
│   │   └── scanner.go   # PATH 扫描和命令检测
│   ├── cache/
│   │   └── cache.go     # JSON 缓存 (24h TTL)
│   └── styles/
│       └── styles.go    # Lip Gloss 样式和图标
├── tasks/               # PRD 文档
├── bin/                 # 构建产物
└── DEVELOPER.md         # 本文档
```

## 核心类型

### View 视图状态

| 常量 | 说明 |
|------|------|
| `ViewListView` | 命令列表视图 |
| `ViewDetailView` | 命令详情视图 |
| `ViewHelpView` | 帮助视图 |

### Filter 过滤类型

| 常量 | 说明 |
|------|------|
| `FilterAll` | 全部命令 |
| `FilterExternal` | 仅外部命令 |
| `FilterBuiltin` | 仅内置命令 |

### ThemeMode 主题

| 常量 | 说明 |
|------|------|
| `ThemeLight` | 浅色主题 |
| `ThemeDark` | 暗色主题 |

## 键盘快捷键

| 按键 | 功能 |
|------|------|
| `j` / `↓` | 向下移动 |
| `k` / `↑` | 向上移动 |
| `Enter` / `l` | 查看详情 |
| `Esc` | 退出搜索 / 返回 / 退出 |
| `/` | 聚焦搜索框 |
| `Tab` | 切换标签 (全部/外部/内置) |
| `1` / `2` / `3` | 筛选命令 (备用) |
| `Ctrl+U` | 清除搜索 |
| `r` | 刷新扫描 |
| `?` | 显示帮助 |
| `Ctrl+T` | 切换主题 |

## 添加新功能流程

1. **创建 PRD**: 在 `tasks/` 目录下创建 `prd-[feature-name].md`
2. **编写测试**: 在 `internal/cmdfinder/app_test.go` 中添加测试
3. **实现功能**: 修改 `internal/cmdfinder/app.go`
4. **运行测试**: `go test ./...`
5. **静态分析**: `go vet ./...`
6. **构建验证**: `go build -o bin/cmdfinder`

## 测试模式

测试使用临时目录作为缓存，不会污染用户的 `~/.cmdfinder/cache.json`。

如需手动清理缓存：
```bash
rm ~/.cmdfinder/cache.json
```
