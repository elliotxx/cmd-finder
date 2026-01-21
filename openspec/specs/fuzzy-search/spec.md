# fuzzy-search Specification

## Purpose
TBD - created by archiving change enhance-search-management. Update Purpose after archive.
## Requirements
### Requirement: 模糊匹配算法

系统**SHALL**支持对命令名称进行模糊匹配，用户输入的部分字符可以匹配到包含这些字符的命令，无论字符位置和连续性。

#### Scenario: 连续字符匹配

用户输入 "git"，系统应匹配到 "git"、"git-flow"、"git-extras" 等包含连续 "git" 的命令。

#### Scenario: 分散字符匹配

用户输入 "gco"，系统应匹配到 "git checkout"、"gcloud"、"cocoapods" 等命令中包含 g-c-o 三个字符的命令。

#### Scenario: 起始字符匹配优先

对于 "go" 输入，"go"、"godoc"、"gofmt" 应排在 "cargo"、"lego" 之前。

### Requirement: 搜索结果排序

模糊搜索结果**SHALL**按匹配度评分降序排列，最高匹配度的结果排在前面。

#### Scenario: 按评分排序

用户输入 "vim" 后，搜索结果中 "vim"、"vimdiff"、"nvim" 应排在 "clvim" 之前。

#### Scenario: 评分相同时按字母序

当多个命令评分相同时，按字母顺序排序。

### Requirement: 搜索性能

对于 2000+ 命令的列表，模糊搜索响应时间**SHALL**控制在 100ms 以内。

#### Scenario: 大列表搜索性能

在包含 3000 个命令的系统中，用户输入后搜索结果应在 100ms 内更新显示。

#### Scenario: 限制结果数量

默认返回最多 50 条搜索结果，避免过多结果影响性能和用户体验。

### Requirement: 搜索模式切换

用户**SHALL**能够在精确搜索和模糊搜索模式之间切换。

#### Scenario: 切换到模糊搜索模式

用户按 `Ctrl+F` 切换到模糊搜索模式，状态栏显示 "模糊搜索" 提示。

#### Scenario: 切换回精确搜索模式

用户再次按 `Ctrl+F` 返回精确搜索模式。

