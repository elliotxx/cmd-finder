# 规范：标签导航

## ADDED Requirements

### Requirement: 应用 MUST 支持 Tab 键正向循环切换所有过滤器
应用在列表视图按 Tab 键时，MUST 能够循环切换所有 5 个过滤器（全部、外部、内置、收藏、最近）。

#### Scenario: 从全部按 Tab 依次切换到最后
**Given** 用户在列表视图且当前过滤器为"全部"
**When** 用户按 Tab 键 4 次
**Then** 过滤器应该依次变为：外部 → 内置 → 收藏 → 最近

#### Scenario: 从最近按 Tab 回到全部
**Given** 用户在列表视图且当前过滤器为"最近"
**When** 用户按 Tab 键 1 次
**Then** 过滤器应该变为"全部"

### Requirement: 应用 MUST 支持 Shift+Tab 反向循环切换所有过滤器
应用在列表视图按 Shift+Tab 键时，MUST 能够反向循环切换所有 5 个过滤器。

#### Scenario: 从全部按 Shift+Tab 反向切换
**Given** 用户在列表视图且当前过滤器为"全部"
**When** 用户按 Shift+Tab 键 1 次
**Then** 过滤器应该变为"最近"

#### Scenario: 从外部按 Shift+Tab 返回全部
**Given** 用户在列表视图且当前过滤器为"外部"
**When** 用户按 Shift+Tab 键 1 次
**Then** 过滤器应该变为"全部"

### Requirement: 应用 MUST 支持在帮助视图按 q 键退出
应用在帮助视图按 q 键时，MUST 返回列表视图。

#### Scenario: 按 q 退出帮助视图
**Given** 用户在帮助视图
**When** 用户按 q 键
**Then** 视图应该切换回列表视图
