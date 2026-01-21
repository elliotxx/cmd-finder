# 任务：修复标签导航和键盘交互

## 任务列表

- [x] 1. 编写测试：验证 Tab 切换包含所有 5 个过滤器
- [x] 2. 编写测试：验证 Shift+Tab 反向切换
- [x] 3. 编写测试：验证帮助页 q 键退出功能
- [x] 4. 修复 `cycleFilter()` 包含所有过滤器
- [x] 5. 添加 `cycleFilterReverse()` 支持反向切换
- [x] 6. 在 `handleListViewKeys` 中添加 Shift+Tab 处理
- [x] 7. 修复帮助视图键盘事件处理
- [x] 8. 运行所有测试验证修复

## 实施摘要

### 代码修改

**internal/cmdfinder/app.go**
- 修改 `cycleFilter()` 函数：将 FilterFavorites 和 FilterRecent 纳入循环
  - 循环顺序：All → External → Builtin → Favorites → Recent → All
- 新增 `cycleFilterReverse()` 函数：支持 Shift+Tab 反向切换
  - 反向顺序：All → Recent → Favorites → Builtin → External → All
- 在 `handleListViewKeys` 中添加 `tea.KeyShiftTab` 处理
- 修复 `handleHelpViewKeys` 函数：正确处理字符键（q、?）

**internal/cmdfinder/app_test.go**
- 新增 `TestTabKey_CyclesAllFilters`：验证 Tab 键循环切换所有 5 个过滤器
- 新增 `TestShiftTabKey_ReverseCyclesAllFilters`：验证 Shift+Tab 反向切换
- 新增 `TestHelpView_QKeyExits`：验证帮助视图 q 键退出
- 更新 `TestUpdate_KeyMsg_Tab_CyclesFilter`：适配 5 个过滤器
- 修复多个 favorites 相关测试的测试隔离问题

### 测试结果
所有模块测试通过（7/7）：
- cmdfinder ✓
- cache ✓
- favorites ✓
- fuzzy ✓
- recent ✓
- scanner ✓
- styles ✓
