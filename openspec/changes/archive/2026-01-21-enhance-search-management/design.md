# Design: enhance-search-management

## 架构决策

### 1. 模糊搜索实现方案

**方案 A: 使用 go-fuzzy 库**
- 优点：成熟稳定，功能完整
- 缺点：引入外部依赖，增加二进制体积

**方案 B: 自定义实现（评分算法）**
- 优点：无额外依赖，完全可控
- 缺点：需要自己实现评分逻辑

**决策**: 采用方案 B，使用简化的评分算法：
- 字符连续匹配加分
- 起始位置匹配加分
- 匹配密度加分

### 2. 收藏数据存储

**存储位置**: `~/.cmdfinder/favorites.json`
**数据结构**:
```go
type Favorites struct {
    Commands []string `json:"commands"` // 命令路径列表
    Updated  int64    `json:"updated"`  // 更新时间戳
}
```

### 3. 最近使用数据存储

**存储位置**: `~/.cmdfinder/recent.json`
**数据结构**:
```go
type RecentUsage struct {
    History   []string `json:"history"`   // 命令路径列表（最近使用的在前面）
    MaxSize   int      `json:"max_size"`  // 最大保存数量
    Updated   int64    `json:"updated"`   // 更新时间戳
}
```

### 4. 主题系统设计

**主题配置结构**:
```go
type Theme struct {
    Name        string
    Background  lipgloss.Color
    Foreground  lipgloss.Color
    Highlight   lipgloss.Color
    Dim         lipgloss.Color
    Accent      lipgloss.Color
    Border      lipgloss.Color
}
```

**支持的主题**:
- `light`: 亮色主题（白底深色字）
- `dark`: 暗色主题（深底浅色字，默认）

## 组件变更

### Model 扩展

```go
type Model struct {
    // 现有字段...
    Favorites   []string      // 收藏命令列表
    RecentUsage []string      // 最近使用记录
    Theme       Theme         // 当前主题
    SearchMode  SearchMode    // SearchExact | SearchFuzzy
}
```

### View 新增

- `ViewFavoritesView`: 收藏夹视图
- `ViewRecentView`: 最近使用视图

### Filter 扩展

```go
type Filter struct {
    // 现有类型...
    FilterFavorites  // 收藏
    FilterRecent     // 最近使用
}
```

## 性能考虑

1. 模糊搜索：对 2000+ 命令进行搜索时，需限制结果数量（默认 50 条）
2. 缓存优化：收藏和最近使用数据独立缓存，避免频繁 IO
3. 懒加载：主题资源按需加载

## 兼容性

1. 旧版本数据迁移：首次启动时检测并迁移旧缓存格式
2. 向后兼容：不改变现有 API 契约

## TDD 流程规范

### 1. 红色阶段（Write Failing Test）
- 先编写测试用例，明确期望的行为
- 运行测试确认失败（红色）
- 测试应覆盖正常路径和边界情况

### 2. 绿色阶段（Make Test Pass）
- 实现最小代码使测试通过
- 不追求完美，重在功能正确
- 保持简单

### 3. 重构阶段（Refactor）
- 优化代码结构和性能
- 消除重复代码
- 确保测试仍然通过

### 测试文件命名规范
```
<功能>_test.go
例: fuzzy_search_test.go, favorites_test.go
```

### 测试函数命名规范
```
Test<功能>_<场景>
例: TestFuzzySearch_ExactMatch, TestFavorites_AddCommand
```

### 测试覆盖率目标
- 核心功能：> 90%
- 整体项目：> 80%
