# command-favorites Specification

## Purpose
TBD - created by archiving change enhance-search-management. Update Purpose after archive.
## Requirements
### Requirement: 收藏命令

用户**SHALL**能够将常用命令添加到收藏夹。

#### Scenario: 收藏当前选中命令

在命令列表中选中 "git" 命令，按 `m` 键，命令被添加到收藏夹，列表中显示星号标识。

#### Scenario: 收藏详情视图命令

在命令详情视图中按 `m` 键收藏当前查看的命令。

#### Scenario: 收藏已存在命令

对已收藏的命令再次按 `m` 键，应提示"命令已在收藏夹中"或取消收藏。

### Requirement: 取消收藏

用户**SHALL**能够从收藏夹移除命令。

#### Scenario: 取消收藏当前选中命令

在收藏夹视图中选中已收藏的命令，按 `m` 键移除收藏。

#### Scenario: 取消收藏非收藏命令

对非收藏命令按 `m` 键应添加收藏，而非取消。

### Requirement: 收藏夹视图

用户**SHALL**能够查看和管理收藏的命令列表。

#### Scenario: 打开收藏夹视图

按 `4` 键或从菜单选择"收藏夹"，进入收藏夹视图，显示所有收藏的命令。

#### Scenario: 收藏夹为空显示

当收藏夹为空时，显示"暂无收藏命令"的提示信息。

#### Scenario: 收藏命令排序

收藏命令按添加时间倒序排列，最近收藏的排在前面。

### Requirement: 收藏持久化

收藏数据**SHALL**持久化存储，应用重启后数据不丢失。

#### Scenario: 重启后数据保留

添加收藏后重启应用，收藏的命令仍然存在。

#### Scenario: 收藏数据存储位置

收藏数据存储在 `~/.cmdfinder/favorites.json` 文件中。

