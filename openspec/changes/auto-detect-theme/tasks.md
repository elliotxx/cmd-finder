# 任务清单：自动检测终端主题

**变更 ID**: auto-detect-theme
**更新日期**: 2026-01-26
**状态**: 已完成

## 任务列表

### 任务 1：检测 macOS 终端主题

- [x] 实现 `COLORFGBG` 环境变量检测
- **文件**: `internal/styles/styles.go`
- **验证**: `go build` 成功

### 任务 2：添加用户配置支持

- [x] 从配置文件读取主题设置
- **文件**: `internal/cache/cache.go`
- **验证**: `go build` 成功

### 任务 3：整合主题检测逻辑

- [x] 在应用初始化时检测主题
- **文件**: `internal/cmdfinder/app.go`
- **验证**: 应用启动时正确应用主题

## 验收检查清单

- [x] 编译成功
- [x] 配置文件存在时读取用户设置
- [x] 配置文件为 "auto" 时自动检测
- [x] 手动切换仍然有效

## 使用说明

### 配置文件

用户可以在 `~/.cmdfinder/cache.json` 中设置主题：

```json
{
  "theme": "auto",   // 自动检测（默认）
  "theme": "light",  // 强制亮色
  "theme": "dark"    // 强制暗色
}
```

### 自动检测规则

- `COLORFGBG` 环境变量以 `0` 结尾 → 暗色主题
- `COLORFGBG` 环境变量以 `15` 结尾 → 亮色主题
