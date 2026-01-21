package fuzzy

import (
	"sort"
	"strings"
)

// Result 模糊搜索结果
type Result struct {
	Original string // 原始字符串
	Matched  string // 匹配部分高亮显示
	Score    int    // 匹配分数（越高越好）
}

// Search 在列表中模糊搜索 query，返回最多 limit 个结果，按分数降序排列
func Search(query string, items []string, limit int) []Result {
	if query == "" || len(items) == 0 {
		return nil
	}

	query = strings.ToLower(query)
	results := make([]Result, 0, len(items))

	for _, item := range items {
		score := calculateScore(query, strings.ToLower(item))
		if score > 0 {
			results = append(results, Result{
				Original: item,
				Matched:  highlightMatch(item, query),
				Score:    score,
			})
		}
	}

	// 按分数降序排序
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		// 分数相同时，按名称长度升序（短的名字优先）
		return len(results[i].Original) < len(results[j].Original)
	})

	// 限制结果数量
	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// calculateScore 计算 query 与 text 的匹配分数
func calculateScore(query, text string) int {
	// 快速检查：包含关系
	if strings.Contains(text, query) {
		// 精确包含给予高分
		return 100 + len(query)*10
	}

	// 检查是否可以通过分散字符匹配
	matched := fuzzyMatch(query, text)
	if !matched {
		return 0
	}

	// 计算分散匹配分数
	score := 50 // 基础分

	// 起始字符匹配加分
	if strings.HasPrefix(text, query[:1]) {
		score += 30
	}

	// 连续匹配加分
	if hasConsecutiveMatch(query, text) {
		score += 20
	}

	// 匹配密度（短字符串匹配得更高）
	density := float64(len(query)) / float64(len(text))
	score += int(density * 30)

	return score
}

// fuzzyMatch 检查 text 是否包含 query 中的所有字符（顺序不要求连续）
func fuzzyMatch(query, text string) bool {
	if query == "" {
		return true
	}

	queryRunes := []rune(query)
	textRunes := []rune(text)

qi := 0
	for _, r := range textRunes {
		if qi < len(queryRunes) && r == queryRunes[qi] {
			qi++
		}
	}
	return qi == len(queryRunes)
}

// hasConsecutiveMatch 检查是否有连续字符匹配
func hasConsecutiveMatch(query, text string) bool {
	query = strings.ToLower(query)
	text = strings.ToLower(text)

	for i := 0; i < len(query)-1; i++ {
		if strings.Contains(text, query[i:i+2]) {
			return true
		}
	}
	return false
}

// highlightMatch 高亮显示匹配部分
func highlightMatch(item, query string) string {
	itemLower := strings.ToLower(item)
	queryLower := strings.ToLower(query)

	if strings.Contains(itemLower, queryLower) {
		idx := strings.Index(itemLower, queryLower)
		return item[:idx] + "[" + item[idx:idx+len(query)] + "]" + item[idx+len(query):]
	}

	// 对于分散匹配，标记所有匹配字符
	var result strings.Builder
	queryRunes := []rune(queryLower)
	textRunes := []rune(itemLower)
	qi := 0

	for _, r := range textRunes {
		if qi < len(queryRunes) && r == queryRunes[qi] {
			result.WriteRune('[')
			result.WriteRune(r)
			result.WriteRune(']')
			qi++
		} else {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// Match 检查单个字符串是否匹配查询（用于简单匹配场景）
// Match 检查单个字符串是否匹配查询（用于简单匹配场景）
func Match(query, text string) bool {
	if query == "" {
		return true
	}
	return fuzzyMatch(strings.ToLower(query), strings.ToLower(text))
}

// MatchScore 计算单个字符串的匹配分数
func MatchScore(query, text string) int {
	if query == "" || text == "" {
		return 0
	}
	return calculateScore(strings.ToLower(query), strings.ToLower(text))
}
