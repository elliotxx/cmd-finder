# 提案：修复标签导航和键盘交互

## 状态
待批准

## 概述
修复 Tab 键切换过滤器的逻辑，增加反向导航支持，确保所有键盘快捷键正常工作。

## 问题

### 1. Tab 键无法切换到收藏和最近命令
当前 `cycleFilter()` 只在 FilterAll、FilterExternal、FilterBuiltin 之间循环，新添加的 FilterFavorites 和 FilterRecent 未包含在切换逻辑中。

### 2. 不支持 Shift+Tab 反向切换标签
当前只支持正向 Tab 切换，没有反向切换功能。

### 3. 帮助页键盘处理问题
帮助视图中 `q` 键在 `case 'q'` 中处理，但 Bubble Tea 的 KeyMsg 在处理字符键时需要检查 Runes，当前实现可能不生效。

## 解决方案

### 修复 Tab 循环
更新 `cycleFilter()` 函数，将所有 5 个过滤器纳入循环：
- FilterAll → FilterExternal → FilterBuiltin → FilterFavorites → FilterRecent → FilterAll

### 添加反向切换
新增 `cycleFilterReverse()` 函数，支持 Shift+Tab 反向切换：
- FilterAll → FilterRecent → FilterFavorites → FilterBuiltin → FilterExternal → FilterAll

### 修复键盘事件处理
确保帮助视图中的字符键（如 `q`）通过 `msg.Runes[0]` 正确处理。

## 影响范围

- `internal/cmdfinder/app.go`: 修改 `cycleFilter()` 和键盘处理逻辑
- `internal/cmdfinder/app_test.go`: 添加新测试用例

## 测试策略
使用 TDD 方法：
1. 先写测试用例验证当前问题
2. 修复代码
3. 确保测试通过
