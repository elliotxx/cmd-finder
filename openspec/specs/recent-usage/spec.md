# recent-usage Specification

## Purpose
TBD - created by archiving change enhance-search-management. Update Purpose after archive.
## Requirements
### Requirement: 记录使用历史

系统**SHALL**自动记录用户查看过的命令。

#### Scenario: 记录查看事件

用户在列表中选中命令并按 Enter 键查看详情，该命令被记录到最近使用历史。

#### Scenario: 重复查看不重复记录

对已在历史中的命令再次查看时，不重复添加，只更新其位置到最前。

#### Scenario: 从详情返回不记录

在详情视图按 Esc 返回列表，不触发记录。

### Requirement: 最近使用视图

用户**SHALL**能够查看最近使用过的命令。

#### Scenario: 打开最近使用视图

按 `5` 键进入最近使用视图，显示最近查看的命令列表。

#### Scenario: 显示最近 N 条记录

最近使用视图默认显示最近 20 条记录，可配置。

#### Scenario: 按时间倒序排列

最近使用的命令排在前面，越早使用的越靠后。

### Requirement: 历史数据持久化

最近使用数据**SHALL**持久化存储。

#### Scenario: 重启后历史保留

应用重启后，最近使用记录仍然存在。

#### Scenario: 历史数据存储位置

最近使用数据存储在 `~/.cmdfinder/recent.json` 文件中。

#### Scenario: 历史数据自动清理

当历史记录超过最大数量时，自动删除最旧的记录。

### Requirement: 历史数据管理

用户**SHALL**能够清空最近使用历史。

#### Scenario: 清空历史记录

在最近使用视图按 `Ctrl+D` 快捷键，清空所有历史记录。

#### Scenario: 确认清空操作

清空历史前显示确认提示，防止误操作。

