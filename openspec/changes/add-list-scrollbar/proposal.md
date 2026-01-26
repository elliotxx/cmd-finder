# Change: 集成列表滚动条

**变更 ID**: add-list-scrollbar
**创建日期**: 2026-01-26
**状态**: 待审批

## Why

当前 cmdfinder 列表视图缺少可视化滚动条，用户无法直观判断当前列表位置和剩余内容。

## What Changes

- 在 `renderListView()` 中计算并设置滚动条参数
- 在列表右侧渲染滚动条
- 同步滚动位置到滚动条模型

## Impact

- Affected specs: list-scrollbar (新增)
- Affected code: `internal/cmdfinder/app.go` (renderListView 方法)
