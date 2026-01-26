# 任务清单：过滤系统命令

**变更 ID**: filter-user-commands
**更新日期**: 2026-01-26
**状态**: 已完成

## 任务列表

### 任务 1：定义系统目录黑名单

- [x] 在 `internal/scanner/` 定义需要排除的系统目录列表
- **文件**: `internal/scanner/scanner.go`
- **验证**: `go build` 成功

### 任务 2：修改扫描逻辑排除系统目录

- [x] 在扫描时跳过黑名单目录中的命令
- **文件**: `internal/scanner/scanner.go`
- **验证**: `go test ./...` 通过

### 任务 3：添加用户目录白名单

- [x] 添加用户常用安装目录识别
- **文件**: `internal/scanner/scanner.go`
- **验证**: `go build` 成功

### 任务 4：更新过滤选项

- [x] 检查现有 Filter 类型是否需要调整
- **验证**: 现有 Filter 类型保持兼容

## 验收检查清单

- [x] 编译成功
- [x] 系统命令（ls, cp, mkdir 等）不再显示
- [x] 用户安装的命令（brew, npx, cargo 等）正常显示
- [x] 测试通过
- [x] 过滤逻辑不影响收藏夹和最近使用功能
