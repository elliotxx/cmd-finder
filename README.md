# cmdfinder

<div align="center">
  <div>
    <img src="./assets/logo.svg" alt="cmdfinder" width="80" height="80">
  </div>

  <h1 style="margin-top: 10px;">cmdfinder</h1>

  <h3>macOS Terminal Command Search Tool</h3>

  <h4>Quickly search and locate installed binary commands in system PATH</h4>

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

## ✨ What's New

- **[2026/01]** Removed built-in command filters for a simpler categorization experience
- **[2026/01]** Improved modal dialog centering for detail view
- **[2025/12]** Added fuzzy search mode (toggle with Ctrl+F)
- **[2025/11]** Added dark/light theme toggle

---

## Why cmdfinder?

When working in the terminal, you often need to find a command's location or view its details. cmdfinder provides an intuitive TUI interface for these tasks.

- **🚀 Fast Search** - Real-time command list filtering with exact and fuzzy modes
- **📁 Smart Filtering** - Filter by type: All/External/Favorites/Recent
- **⭐ Favorites Management** - Star frequently used commands for quick access
- **🎨 Theme Toggle** - Dark and light themes for different environments
- **⌨️ Keyboard-First** - Full keyboard support, maintaining terminal workflow

---

## Quick Start

```bash
# Clone and build
git clone https://github.com/elliotxx/cmd-finder.git
cd cmd-finder
go build -o bin/cmdfinder

# Run
./bin/cmdfinder
```

> **Requirements**: Go 1.24+, macOS
>
> **Tip**: Move the binary to a PATH directory for global access:
> ```bash
> mv bin/cmdfinder /usr/local/bin/
> ```

---

## Features

### Search & Filtering

| Feature | Description |
|---------|-------------|
| Real-time Search | Filter command list instantly by typing keywords |
| Fuzzy Search | Support fzf-style partial matching (Ctrl+F toggle) |
| Command Categories | Filter by type: All/External/Favorites/Recent |

### Command Management

| Feature | Description |
|---------|-------------|
| View Details | Show command path, size, permissions, type |
| Favorite Commands | Press `m` to favorite or unfavorite |
| Recent Usage | Automatically record viewing history (press `4` to view) |
| Execute Command | Press `Enter` in detail view to execute |

### UI & Themes

| Feature | Description |
|---------|-------------|
| Theme Toggle | Dark/Light theme switch (Ctrl+T) |
| Status Bar | Bottom status bar shows search mode and match count |
| Cache Acceleration | Cache after first scan, load directly on startup |

---

## Keyboard Shortcuts

### Navigation

| Key | Action |
|-----|--------|
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `h` | Return to list (vim mode) |
| `l` / `Enter` | View details (vim mode) |

### Search

| Key | Action |
|-----|--------|
| `/` | Focus search box |
| `i` | Focus search box in vim mode |
| `Esc` / `q` | Return or exit search |
| `Ctrl+U` | Clear search |

### Filtering

| Key | Action |
|-----|--------|
| `Tab` | Cycle filter tags forward |
| `Shift+Tab` | Cycle filter tags backward |
| `1` | All commands |
| `2` | External commands only |
| `4` | Favorites |
| `5` | Recent |

### Actions

| Key | Action |
|-----|--------|
| `m` | Toggle favorite |
| `r` | Rescan PATH |
| `?` | Show help |
| `Ctrl+T` | Toggle theme |
| `Ctrl+F` | Toggle search mode (exact/fuzzy) |

---

## Installation

### Option 1: Build from Source

```bash
git clone https://github.com/elliotxx/cmd-finder.git
cd cmd-finder
go build -o bin/cmdfinder
```

### Option 2: Run Directly

```bash
go run .
```

### Option 3: Install Globally

```bash
# Install to GOPATH
go install github.com/elliotxx/cmd-finder@latest

# Or move built binary to PATH
mv bin/cmdfinder /usr/local/bin/
```

---

## Testing

```bash
# Run all tests
go test ./...

# View test coverage
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

---

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      main.go                            │
│                    (Entry Point)                        │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                   cmdfinder/app.go                      │
│                   (Model, View, Update)                 │
│  • Handle user input                                    │
│  • Coordinate modules                                   │
│  • Render UI                                            │
└──────────┬──────────┬──────────┬──────────┬─────────────┘
           │          │          │          │
     ┌─────┘    ┌─────┘    ┌─────┘    ┌─────┘
     ▼          ▼          ▼          ▼
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│ scanner │ │  cache  │ │favorites│ │  recent │
│         │ │         │ │         │ │         │
│ PATH    │ │ Command │ │ Favorites│ │ Recent │
│ Scan    │ │ Cache   │ │ Manager │ │ Records│
└─────────┘ └─────────┘ └─────────┘ └─────────┘
```

### Core Modules

| Module | Responsibility |
|--------|----------------|
| `scanner` | Traverse system PATH, detect executables |
| `cache` | Local scan result cache (24h TTL) |
| `favorites` | User's favorite commands |
| `recent` | Recently used commands |
| `fuzzy` | Fuzzy search algorithm |
| `styles` | Lip Gloss styles and themes |
| `ui` | UI component adapters |

---

## Data Storage

| Data | Path | Description |
|------|------|-------------|
| Cache | `~/.cmdfinder/cache.json` | Scan results, 24h TTL |
| Favorites | `~/.cmdfinder/favorites.json` | User's favorite commands |
| Recent | `~/.cmdfinder/recent.json` | Recently used commands |

---

## Tech Stack

- **Bubble Tea** - TUI framework
- **Lip Gloss** - Style engine
- **Go 1.24+** - Development language

---

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Quick Start for Contributors

```bash
# Fork and clone
git clone https://github.com/YOUR_USERNAME/cmd-finder.git

# Create feature branch
git checkout -b feature/your-feature

# Commit changes
git commit -m "Add feature: description"

# Push to remote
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
