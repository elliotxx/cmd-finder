# Change: 自动检测终端主题

**变更 ID**: auto-detect-theme
**创建日期**: 2026-01-26
**状态**: 待审批

## Why

当前用户需要手动切换主题（Ctrl+T），无法根据终端自动主题设置。建议增加自动检测功能，应用启动时自动匹配终端主题。

## What Changes

- 检测 macOS Terminal/iTerm2 的 `COLORFGBG` 环境变量
- 用户可在配置文件中设置主题偏好
- 支持 "auto" 模式自动检测，或指定 "light"/"dark"

## Impact

- Affected specs: theme-support
- Affected code: `internal/styles/styles.go`, `internal/cmdfinder/app.go`, `internal/cache/cache.go`
