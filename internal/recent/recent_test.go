package recent

import (
	"os"
	"testing"
	"time"
)

// TestConfig 设置测试目录
func TestMain(m *testing.M) {
	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "recent-test-*")
	if err != nil {
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	SetConfig(Config{CacheDir: tmpDir, MaxSize: 5})

	code := m.Run()
	os.Exit(code)
}

// TestLoad_EmptyFile 加载空文件返回空记录
func TestLoad_EmptyFile(t *testing.T) {
	recent, err := Load()

	if err != nil {
		t.Fatalf("期望无错误，但得到: %v", err)
	}

	if recent == nil {
		t.Fatal("期望返回 RecentUsage 对象，但返回 nil")
	}

	if !IsEmpty(recent) {
		t.Errorf("期望空记录，但有 %d 条", Len(recent))
	}
}

// TestAdd_AddCommand 添加命令到最近使用
func TestAdd_AddCommand(t *testing.T) {
	recent := &RecentUsage{
		History: []string{},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	recent = Add(recent, "git")

	if !Contains(recent, "git") {
		t.Error("期望 'git' 在最近使用中")
	}

	if Len(recent) != 1 {
		t.Errorf("期望记录数量为 1，但有 %d", Len(recent))
	}
}

// TestAdd_MultipleCommands 添加多个命令
func TestAdd_MultipleCommands(t *testing.T) {
	recent := &RecentUsage{
		History: []string{},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	recent = Add(recent, "git")
	recent = Add(recent, "docker")
	recent = Add(recent, "go")

	if Len(recent) != 3 {
		t.Errorf("期望记录数量为 3，但有 %d", Len(recent))
	}

	// 新添加的应该在最前面
	if recent.History[0] != "go" {
		t.Errorf("期望 'go' 在第一位，但得到 '%s'", recent.History[0])
	}
}

// TestAdd_DuplicateCommand 重复添加应移到最前面
func TestAdd_DuplicateCommand(t *testing.T) {
	recent := &RecentUsage{
		History: []string{"git", "docker", "go"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	// 再次添加 git
	recent = Add(recent, "git")

	if Len(recent) != 3 {
		t.Errorf("期望记录数量仍为 3，但有 %d", Len(recent))
	}

	// git 应该在最前面
	if recent.History[0] != "git" {
		t.Errorf("期望 'git' 在第一位，但得到 '%s'", recent.History[0])
	}
}

// TestAdd_MaxSizeLimit 超过最大数量自动清理
func TestAdd_MaxSizeLimit(t *testing.T) {
	recent := &RecentUsage{
		History: []string{"cmd1", "cmd2", "cmd3", "cmd4", "cmd5"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	// 添加新命令
	recent = Add(recent, "cmd6")

	if Len(recent) != 5 {
		t.Errorf("期望记录数量为 5，但有 %d", Len(recent))
	}

	// 最旧的 cmd5 应该被移除（FIFO：最先添加的最先移除）
	// History 顺序: [cmd6, cmd1, cmd2, cmd3, cmd4]，cmd5 被移除
	if Contains(recent, "cmd5") {
		t.Error("期望 'cmd5' 被移除（超过最大数量，FIFO）")
	}

	// cmd6 应该在最前面
	if recent.History[0] != "cmd6" {
		t.Errorf("期望 'cmd6' 在第一位，但得到 '%s'", recent.History[0])
	}
}

// TestSaveAndLoad 保存和加载
func TestSaveAndLoad(t *testing.T) {
	original := &RecentUsage{
		History: []string{"git", "docker", "go", "vim"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	// 保存
	if err := Save(original); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	// 加载
	loaded, err := Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	if Len(loaded) != Len(original) {
		t.Errorf("期望 %d 条，但加载了 %d 条", Len(original), Len(loaded))
	}

	for _, cmd := range original.History {
		if !Contains(loaded, cmd) {
			t.Errorf("期望 '%s' 在加载的记录中", cmd)
		}
	}
}

// TestClear 清空记录
func TestClear(t *testing.T) {
	recent := &RecentUsage{
		History: []string{"git", "docker", "go"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	recent = Clear(recent)

	if !IsEmpty(recent) {
		t.Errorf("期望空记录，但有 %d 条", Len(recent))
	}
}

// TestIsEmpty 空检查
func TestIsEmpty(t *testing.T) {
	empty := &RecentUsage{History: []string{}}
	nonEmpty := &RecentUsage{History: []string{"git"}}

	if !IsEmpty(empty) {
		t.Error("期望空记录返回 true")
	}

	if IsEmpty(nonEmpty) {
		t.Error("期望非空记录返回 false")
	}
}

// TestContains 检查命令是否在记录中
func TestContains(t *testing.T) {
	recent := &RecentUsage{
		History: []string{"git", "docker"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	if !Contains(recent, "git") {
		t.Error("期望 'git' 在记录中")
	}

	if !Contains(recent, "docker") {
		t.Error("期望 'docker' 在记录中")
	}

	if Contains(recent, "go") {
		t.Error("期望 'go' 不在记录中")
	}
}

// TestGetAll 获取所有记录
func TestGetAll(t *testing.T) {
	recent := &RecentUsage{
		History: []string{"git", "docker", "go"},
		MaxSize: 5,
		Updated: time.Now().Unix(),
	}

	all := GetAll(recent)

	if len(all) != 3 {
		t.Errorf("期望 3 条，但得到 %d 条", len(all))
	}

	if all[0] != "git" {
		t.Errorf("期望 'git' 在第一位，但得到 '%s'", all[0])
	}
}
