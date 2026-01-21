# Tasks: enhance-search-management

## 阶段 1: 模糊搜索功能

- [x] 研究并选择模糊搜索库（go-fuzzy 或自定义实现） - 使用自定义实现
- [x] 设计模糊搜索算法评分逻辑
- [x] 在搜索框输入时触发模糊搜索
- [x] 搜索结果按匹配度排序
- [x] 添加模糊搜索性能测试
- [x] 更新文档说明模糊搜索行为

## 阶段 2: 收藏夹功能

- [x] 设计收藏夹数据结构（存储位置：~/.cmdfinder/favorites.json）
- [x] 添加收藏/取消收藏快捷键（使用 'm' 键）
- [x] 实现收藏夹视图（独立过滤视图）
- [x] 在命令列表中显示收藏标识（星号图标）
- [x] 支持拖拽排序收藏命令 - 简化实现：按添加时间排序
- [x] 添加收藏夹 CRUD API

## 阶段 3: 最近使用功能

- [x] 设计最近使用数据结构（存储最近 N 条记录）
- [x] 记录命令选择事件（Enter 键触发）
- [x] 实现最近使用视图
- [x] 在启动时加载最近使用数据
- [x] 添加最近使用数量配置（默认 20 条）

## 阶段 4: UI 美化与主题支持

- [x] 提取可配置的样式常量
- [x] 设计暗色主题配色方案
- [x] 实现主题切换快捷键（Ctrl+T）
- [x] 优化列表项间距和视觉层次
- [x] 添加加载状态和空状态视觉反馈
- [x] 改进帮助面板的布局和可读性

## 阶段 5: TDD 测试驱动开发

### 模糊搜索测试用例
- [x] TestFuzzySearch_ExactMatch (精确匹配应返回最高分)
- [x] TestFuzzySearch_PartialMatch (部分字符匹配)
- [x] TestFuzzySearch_ScatteredMatch (分散字符匹配)
- [x] TestFuzzySearch_SortByScore (结果按评分排序)
- [x] TestFuzzySearch_Performance (100ms 内返回 2000+ 结果)
- [x] TestFuzzySearch_EmptyResult (无匹配时返回空)
- [x] TestFuzzySearch_CaseInsensitive (大小写不敏感)

### 收藏夹测试用例
- [x] TestFavorites_AddCommand (添加命令到收藏)
- [x] TestFavorites_RemoveCommand (从收藏移除命令)
- [x] TestFavorites_DuplicateAdd (重复添加应提示或忽略)
- [x] TestFavorites_Persistence (重启后数据保留)
- [x] TestFavorites_LoadFromFile (从文件加载收藏)
- [x] TestFavorites_SaveToFile (保存收藏到文件)
- [x] TestFavorites_EmptyState (空收藏夹显示)
- [x] TestFavorites_OrderByTime (按添加时间排序)

### 最近使用测试用例
- [x] TestRecentUsage_RecordView (记录查看事件)
- [x] TestRecentUsage_NoDuplicate (不重复记录相同命令)
- [x] TestRecentUsage_MoveToFront (重复查看时移到最前)
- [x] TestRecentUsage_MaxSizeLimit (超过最大数量自动清理)
- [x] TestRecentUsage_Persistence (重启后历史保留)
- [x] TestRecentUsage_ClearHistory (清空历史记录)
- [x] TestRecentUsage_ConfirmClear (清空前确认)
- [x] TestRecentUsage_LoadFromFile (从文件加载历史)

### 主题测试用例
- [x] TestTheme_SwitchBetweenLightDark (切换亮色/暗色主题)
- [x] TestTheme_Persistence (重启后主题保留)
- [x] TestTheme_DefaultIsDark (默认暗色主题)
- [x] TestTheme_ApplyColors (正确应用主题颜色)
- [x] TestTheme_UpdateAllViews (主题更新影响所有视图)

### 稳定性测试用例
- [x] TestCache_InvalidJSON (无效缓存文件的回退处理)
- [x] TestCache_ExpiredTTL (过期缓存的重新扫描)
- [x] TestScanner_EmptyPATH (空 PATH 环境变量的处理)
- [x] TestScanner_PermissionDenied (权限不足的优雅处理)
- [x] TestModel_ConcurrentAccess (并发安全)
- [x] TestSearch_EmptyInput (空输入的处理)
- [x] TestSearch_SpecialChars (特殊字符的转义处理)

### 集成测试
- [x] TestIntegration_FullWorkflow (完整用户流程测试)
- [x] TestIntegration_AllViews (所有视图切换测试)
- [x] TestIntegration_KeyboardShortcuts (所有快捷键测试)

## 阶段 6: 收尾工作

- [x] 更新 README.md
- [x] 更新 CLAUDE.md 开发原则
- [x] 代码审查和重构
- [x] 创建 release tag（如适用）
