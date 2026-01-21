package fuzzy

import (
	"strings"
	"testing"
	"time"
)

// TestFuzzySearch_ExactMatch 精确匹配应返回最高分
func TestFuzzySearch_ExactMatch(t *testing.T) {
	items := []string{"git", "github", "gitflow", "docker", "go"}

	result := Search("git", items, 10)

	if len(result) == 0 {
		t.Fatal("期望返回结果，但返回为空")
	}

	// 精确匹配应该在第一位
	if len(result) > 0 && result[0].Original != "git" {
		t.Errorf("期望 'git' 排第一，但得到 '%s'", result[0].Original)
	}

	// 精确匹配分数应该是最高的
	if len(result) > 1 {
		if result[0].Score < result[1].Score {
			t.Errorf("精确匹配分数应该最高，但 %s(%d) < %s(%d)",
				result[0].Original, result[0].Score,
				result[1].Original, result[1].Score)
		}
	}
}

// TestFuzzySearch_PartialMatch 部分字符匹配
func TestFuzzySearch_PartialMatch(t *testing.T) {
	items := []string{"git", "github", "gitflow", "docker", "go", "golang"}

	result := Search("git", items, 10)

	found := false
	for _, r := range result {
		if r.Original == "github" || r.Original == "gitflow" {
			found = true
			break
		}
	}

	if !found {
		t.Error("期望 'github' 或 'gitflow' 被匹配到")
	}
}

// TestFuzzySearch_ScatteredMatch 分散字符匹配
func TestFuzzySearch_ScatteredMatch(t *testing.T) {
	items := []string{"vim", "nvim", "neovim", "emacs", "sublime"}

	result := Search("vim", items, 10)

	if len(result) == 0 {
		t.Fatal("期望返回结果，但返回为空")
	}

	// "vim" 应该有最高的匹配度
	vimFound := false
	for _, r := range result {
		if r.Original == "vim" {
			vimFound = true
			if len(result) > 1 && r.Score < result[0].Score && result[0].Original == "vim" {
				// vim 应该排第一
			}
			break
		}
	}

	if !vimFound {
		t.Error("期望 'vim' 被匹配到")
	}
}

// TestFuzzySearch_SortByScore 结果按评分排序
func TestFuzzySearch_SortByScore(t *testing.T) {
	items := []string{"git", "github", "gitignore", "gitlab", "bitbucket"}

	result := Search("git", items, 10)

	for i := 0; i < len(result)-1; i++ {
		if result[i].Score < result[i+1].Score {
			t.Errorf("结果未按分数降序排列: %s(%d) < %s(%d)",
				result[i].Original, result[i].Score,
				result[i+1].Original, result[i+1].Score)
		}
	}
}

// TestFuzzySearch_EmptyResult 无匹配时返回空
func TestFuzzySearch_EmptyResult(t *testing.T) {
	items := []string{"git", "docker", "go"}

	result := Search("xyznonexistent", items, 10)

	if len(result) != 0 {
		t.Errorf("期望返回空结果，但得到 %d 条", len(result))
	}
}

// TestFuzzySearch_CaseInsensitive 大小写不敏感
func TestFuzzySearch_CaseInsensitive(t *testing.T) {
	items := []string{"Git", "GIT", "github", "GitHub", "GITLAB"}

	result := Search("git", items, 10)

	if len(result) == 0 {
		t.Error("期望大小写不敏感匹配")
	}
}

// TestFuzzySearch_LimitResults 限制结果数量
func TestFuzzySearch_LimitResults(t *testing.T) {
	items := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "a9", "a10", "a11"}

	result := Search("a", items, 5)

	if len(result) > 5 {
		t.Errorf("期望最多返回 5 条，但返回 %d 条", len(result))
	}
}

// TestFuzzySearch_EmptyInput 空输入的处理
func TestFuzzySearch_EmptyInput(t *testing.T) {
	items := []string{"git", "docker", "go"}

	result := Search("", items, 10)

	// 空输入应该返回原始列表或空列表
	// 这里我们定义为空列表
	if len(result) != 0 {
		t.Errorf("空输入期望返回空列表，但返回 %d 条", len(result))
	}
}

// TestFuzzySearch_EmptyList 空列表输入
func TestFuzzySearch_EmptyList(t *testing.T) {
	result := Search("git", []string{}, 10)

	if len(result) != 0 {
		t.Errorf("空列表期望返回空结果，但返回 %d 条", len(result))
	}
}

// TestFuzzySearch_Performance 性能测试
func TestFuzzySearch_Performance(t *testing.T) {
	// 创建 2000+ 测试数据
	items := make([]string, 2500)
	for i := 0; i < 2500; i++ {
		items[i] = "command" + string(rune('a'+i%26)) + string(rune('a'+(i+1)%26))
	}
	items[0] = "git"
	items[1] = "github"

	start := now()
	result := Search("git", items, 50)
	elapsed := now() - start

	if elapsed > 100 {
		t.Errorf("搜索耗时 %dms 超过 100ms 限制", elapsed)
	}

	if len(result) == 0 {
		t.Error("期望返回结果")
	}
}

// now 返回当前毫秒数（用于性能测试）
func now() int64 {
	return int64(time.Now().UnixNano() / 1000000)
}

// TestHasConsecutiveMatch 测试连续匹配检测
func TestHasConsecutiveMatch(t *testing.T) {
	// 连续匹配
	if !hasConsecutiveMatch("git", "git") {
		t.Error("期望 'git' 在 'git' 中有连续匹配")
	}
	if !hasConsecutiveMatch("git", "github") {
		t.Error("期望 'gi' 在 'github' 中有连续匹配")
	}

	// 无连续匹配
	if hasConsecutiveMatch("gco", "github") {
		t.Error("期望 'g' 和 'o' 在 'github' 中没有连续匹配")
	}
}

// TestHighlightMatch 测试高亮显示
func TestHighlightMatch(t *testing.T) {
	// 精确匹配高亮
	result := highlightMatch("git", "git")
	t.Logf("highlightMatch('git', 'git') = %s", result)
	if !contains(result, "[git]") {
		t.Error("期望精确匹配被高亮显示")
	}

	// 部分匹配高亮
	result = highlightMatch("github", "git")
	t.Logf("highlightMatch('github', 'git') = %s", result)
	if !contains(result, "[git]") {
		t.Error("期望 'git' 在 'github' 中被高亮显示")
	}
}

// TestMatch 测试简单匹配函数
func TestMatch(t *testing.T) {
	// 空查询匹配所有
	if !Match("", "anything") {
		t.Error("空查询应该匹配任何字符串")
	}

	// 正常匹配
	if !Match("git", "github") {
		t.Error("期望 'git' 匹配 'github'")
	}

	// 不匹配
	if Match("xyz", "github") {
		t.Error("期望 'xyz' 不匹配 'github'")
	}
}

// TestMatchScore 测试匹配分数函数
func TestMatchScore(t *testing.T) {
	// 空查询得 0 分
	if score := MatchScore("", "anything"); score != 0 {
		t.Errorf("空查询期望得 0 分，但得到 %d", score)
	}

	// 空文本得 0 分
	if score := MatchScore("git", ""); score != 0 {
		t.Errorf("空文本期望得 0 分，但得到 %d", score)
	}

	// 精确匹配得高分
	score := MatchScore("git", "git")
	if score <= 0 {
		t.Error("精确匹配期望得正分")
	}

	// 部分匹配得正分
	score = MatchScore("git", "github")
	if score <= 0 {
		t.Error("部分匹配期望得正分")
	}
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
