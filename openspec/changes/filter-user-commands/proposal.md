# Change: 过滤系统命令，只显示用户安装的命令

**变更 ID**: filter-user-commands
**创建日期**: 2026-01-26
**状态**: 待审批

## Why

当前 cmdfinder 扫描并展示 PATH 中的所有命令（包括系统自带的 `ls`、`cp`、`grep` 等），导致列表过长，用户难以找到自己安装的工具（如 `brew`、`npx`、`cargo` 安装的命令）。

## What Changes

- 修改扫描逻辑，排除系统目录中的命令
- 添加系统目录黑名单配置
- 只展示用户安装或自定义目录中的命令

## Impact

- Affected specs: command-favorites, fuzzy-search, recent-usage (过滤后的命令列表)
- Affected code: `internal/scanner/scanner.go`
