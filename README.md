# cmdfinder

<div align="center">
  <div>
    <img src="./assets/logo.svg" alt="cmdfinder" width="80" height="80">
  </div>

  <h1 style="margin-top: 10px;">cmdfinder</h1>

  <h3>macOS 终端命令搜索工具</h3>

  <h4>在系统 PATH 中快速搜索和定位已安装的二进制命令</h4>

  <div align="center">
    <a href="https://github.com/elliotxx/cmd-finder/blob/main/LICENSE">
      <img alt="License" src="https://img.shields.io/badge/License-MIT-green"/>
    </a>
    <a href="https://go.dev/">
      <img alt="Go" src="https://img.shields.io/badge/Go-1.24+-blue.svg"/>
    </a>
    <a href="https://github.com/elliotxx/cmd-finder">
      <img alt="Platform" src="https://img.shields.io/badge/Platform-macOS-lightgrey"/>
    </a>
  </div>

  <p>
    <a href="#why-cmdfinder">Why cmdfinder?</a>
    ◆ <a href="#quick-start">Quick Start</a>
    ◆ <a href="#features">Features</a>
    ◆ <a href="#keyboard-shortcuts">Shortcuts</a>
    ◆ <a href="#installation">Installation</a>
    ◆ <a href="#architecture">Architecture</a>
  </p>

  <p>
    <strong>English</strong> | <a href="README_CN.md"><strong>中文</strong></a>
  </p>
</div>

---

## ✨ 最新动态

- **[2026/01]** 移除了内置命令过滤器，简化分类体验
- **[2026/01]** 改进详情视图模态框居中显示
- **[2025/12]** 新增模糊搜索模式（Ctrl+F 切换）
- **[2025/11]** 添加暗色/亮色主题切换功能

---

## Why cmdfinder?

在终端工作时，经常需要查找某个命令的位置或查看其详细信息。cmdfinder 提供了一个直观的 TUI 界面来完成这些任务。

- **🚀 快速搜索** - 实时过滤命令列表，支持精确和模糊两种模式
- **📁 智能分类** - 按类型筛选：全部/外部/收藏/最近
- **⭐ 收藏管理** - 收藏常用命令，快速访问
- **🎨 主题切换** - 暗色和亮色主题，适应不同环境
- **⌨️ 键盘优先** - 全程支持键盘操作，保持终端工作流

---

## Quick Start

```bash
# 克隆并构建
git clone https://github.com/elliotxx/cmd-finder.git
cd cmd-finder
go build -o bin/cmdfinder

# 运行
./bin/cmdfinder
```

> **依赖**：Go 1.24+，macOS 操作系统
>
> **提示**：将二进制文件移动到 PATH 中的目录即可全局使用：
> ```bash
> mv bin/cmdfinder /usr/local/bin/
> ```

---

## Features

### 搜索与过滤

| 功能 | 说明 |
|------|------|
| 实时搜索 | 输入关键词即时过滤命令列表 |
| 模糊搜索 | 支持 fzf 风格的部分匹配（`Ctrl+F` 切换） |
| 命令分类 | 按类型筛选：全部/外部/收藏/最近 |

### 命令管理

| 功能 | 说明 |
|------|------|
| 查看详情 | 显示命令路径、大小、权限、类型 |
| 收藏命令 | 按 `m` 键收藏或取消 |
| 最近使用 | 自动记录查看历史（`4` 键查看） |
| 执行命令 | 在详情页按 `Enter` 执行 |

### 界面与主题

| 功能 | 说明 |
|------|------|
| 主题切换 | 暗色/亮色主题切换（`Ctrl+T`） |
| 状态提示 | 底部状态栏显示搜索模式和匹配数量 |
| 缓存加速 | 首次扫描后缓存，启动时直接加载 |

---

## Keyboard Shortcuts

### 导航

| 按键 | 动作 |
|------|------|
| `j` / `↓` | 向下移动 |
| `k` / `↑` | 向上移动 |
| `h` | 返回列表（vim 模式） |
| `l` / `Enter` | 查看详情（vim 模式） |

### 搜索

| 按键 | 动作 |
|------|------|
| `/` | 聚焦搜索框 |
| `i` | vim 模式下聚焦搜索框 |
| `Esc` / `q` | 返回或退出搜索 |
| `Ctrl+U` | 清除搜索 |

### 过滤

| 按键 | 动作 |
|------|------|
| `Tab` | 正向切换过滤标签 |
| `Shift+Tab` | 反向切换过滤标签 |
| `1` | 全部命令 |
| `2` | 仅外部命令 |
| `4` | 收藏的命令 |
| `5` | 最近使用 |

### 操作

| 按键 | 动作 |
|------|------|
| `m` | 收藏或取消收藏 |
| `r` | 重新扫描 PATH |
| `?` | 显示帮助 |
| `Ctrl+T` | 切换主题 |
| `Ctrl+F` | 切换搜索模式（精确/模糊） |

---

## Installation

### 方式一：从源码构建

```bash
git clone https://github.com/elliotxx/cmd-finder.git
cd cmd-finder
go build -o bin/cmdfinder
```

### 方式二：直接运行

```bash
go run .
```

### 方式三：全局安装

```bash
# 安装到 GOPATH
go install github.com/elliotxx/cmd-finder@latest

# 或将构建好的二进制移动到 PATH
mv bin/cmdfinder /usr/local/bin/
```

---

## Testing

```bash
# 运行所有测试
go test ./...

# 查看测试覆盖率
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

---

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      main.go                            │
│                    (程序入口)                           │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                   cmdfinder/app.go                      │
│                   (Model, View, Update)                 │
│  • 处理用户输入                                          │
│  • 协调各模块                                           │
│  • 渲染界面                                             │
└──────────┬──────────┬──────────┬──────────┬─────────────┘
           │          │          │          │
     ┌─────┘    ┌─────┘    ┌─────┘    ┌─────┘
     ▼          ▼          ▼          ▼
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│ scanner │ │  cache  │ │favorites│ │  recent │
│         │ │         │ │         │ │         │
│ PATH    │ │ 命令    │ │ 收藏    │ │ 最近    │
│ 扫描    │ │ 缓存    │ │ 管理    │ │ 记录    │
└─────────┘ └─────────┘ └─────────┘ └─────────┘
```

### 核心模块

| 模块 | 职责 |
|------|------|
| `scanner` | 遍历系统 PATH，检测可执行文件 |
| `cache` | 扫描结果本地缓存（24h TTL） |
| `favorites` | 用户收藏的命令列表 |
| `recent` | 最近使用记录 |
| `fuzzy` | 模糊搜索算法 |
| `styles` | Lip Gloss 样式与主题 |
| `ui` | UI 组件适配器 |

---

## Data Storage

| 数据 | 路径 | 说明 |
|------|------|------|
| 缓存 | `~/.cmdfinder/cache.json` | 扫描结果，24小时有效 |
| 收藏 | `~/.cmdfinder/favorites.json` | 用户收藏的命令 |
| 最近 | `~/.cmdfinder/recent.json` | 最近使用的命令 |

---

## Tech Stack

- **Bubble Tea** - TUI 框架
- **Lip Gloss** - 样式引擎
- **Go 1.24+** - 开发语言

---

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Quick Start for Contributors

```bash
# Fork 后克隆
git clone https://github.com/YOUR_USERNAME/cmd-finder.git

# 创建特性分支
git checkout -b feature/your-feature

# 提交更改
git commit -m "Add feature: description"

# 推送到远程
git push origin feature/your-feature
```

### Contribution Areas

- **Feature Development**: Add new features and capabilities
- **Bug Fixes**: Fix issues and improve stability
- **Documentation**: Improve guides, examples, and tutorials
- **Testing**: Add tests and improve test coverage
- **Performance**: Optimize code and improve efficiency
- **Design**: Improve UI/UX and visual elements

---

## License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

---

<div align="center">
  <p>
    <strong>Built with ❤️ using Bubble Tea</strong><br>
    <sub>macOS Terminal Command Search Tool</sub>
  </p>
</div>
