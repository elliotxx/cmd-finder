package favorites

import (
	"os"
	"testing"
	"time"
)

// TestConfig 设置测试目录
func TestMain(m *testing.M) {
	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "favorites-test-*")
	if err != nil {
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	SetConfig(Config{CacheDir: tmpDir})

	code := m.Run()
	os.Exit(code)
}

// TestLoad_EmptyFile 加载空文件返回空收藏
func TestLoad_EmptyFile(t *testing.T) {
	favorites, err := Load()

	if err != nil {
		t.Fatalf("期望无错误，但得到: %v", err)
	}

	if favorites == nil {
		t.Fatal("期望返回 Favorites 对象，但返回 nil")
	}

	if !IsEmpty(favorites) {
		t.Errorf("期望空收藏，但有 %d 条", Len(favorites))
	}
}

// TestAdd_AddCommand 添加命令到收藏
func TestAdd_AddCommand(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{},
		Updated:  time.Now().Unix(),
	}

	favorites = Add(favorites, "git")

	if !Contains(favorites, "git") {
		t.Error("期望 'git' 在收藏中")
	}

	if Len(favorites) != 1 {
		t.Errorf("期望收藏数量为 1，但有 %d", Len(favorites))
	}
}

// TestAdd_MultipleCommands 添加多个命令
func TestAdd_MultipleCommands(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{},
		Updated:  time.Now().Unix(),
	}

	favorites = Add(favorites, "git")
	favorites = Add(favorites, "docker")
	favorites = Add(favorites, "go")

	if Len(favorites) != 3 {
		t.Errorf("期望收藏数量为 3，但有 %d", Len(favorites))
	}

	// 新添加的应该在最前面
	if favorites.Commands[0] != "go" {
		t.Errorf("期望 'go' 在第一位，但得到 '%s'", favorites.Commands[0])
	}
}

// TestAdd_DuplicateCommand 重复添加应在最前面
func TestAdd_DuplicateCommand(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{"git", "docker", "go"},
		Updated:  time.Now().Unix(),
	}

	// 再次添加 git
	favorites = Add(favorites, "git")

	if Len(favorites) != 3 {
		t.Errorf("期望收藏数量仍为 3，但有 %d", Len(favorites))
	}

	// git 应该在最前面
	if favorites.Commands[0] != "git" {
		t.Errorf("期望 'git' 在第一位，但得到 '%s'", favorites.Commands[0])
	}
}

// TestRemove_RemoveCommand 从收藏移除命令
func TestRemove_RemoveCommand(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{"git", "docker", "go"},
		Updated:  time.Now().Unix(),
	}

	favorites = Remove(favorites, "docker")

	if Contains(favorites, "docker") {
		t.Error("期望 'docker' 不在收藏中")
	}

	if Len(favorites) != 2 {
		t.Errorf("期望收藏数量为 2，但有 %d", Len(favorites))
	}
}

// TestRemove_NonExistentCommand 移除不存在的命令不应出错
func TestRemove_NonExistentCommand(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{"git", "docker"},
		Updated:  time.Now().Unix(),
	}

	originalLen := Len(favorites)
	favorites = Remove(favorites, "nonexistent")

	if Len(favorites) != originalLen {
		t.Errorf("期望收藏数量不变，但有 %d", Len(favorites))
	}
}

// TestContains_Contains 检查命令是否在收藏中
func TestContains_Contains(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{"git", "docker"},
		Updated:  time.Now().Unix(),
	}

	if !Contains(favorites, "git") {
		t.Error("期望 'git' 在收藏中")
	}

	if !Contains(favorites, "docker") {
		t.Error("期望 'docker' 在收藏中")
	}

	if Contains(favorites, "go") {
		t.Error("期望 'go' 不在收藏中")
	}
}

// TestSaveAndLoad 保存和加载
func TestSaveAndLoad(t *testing.T) {
	original := &Favorites{
		Commands: []string{"git", "docker", "go", "vim"},
		Updated:  time.Now().Unix(),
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

	for _, cmd := range original.Commands {
		if !Contains(loaded, cmd) {
			t.Errorf("期望 '%s' 在加载的收藏中", cmd)
		}
	}
}

// TestClear 清空收藏
func TestClear(t *testing.T) {
	favorites := &Favorites{
		Commands: []string{"git", "docker", "go"},
		Updated:  time.Now().Unix(),
	}

	favorites = Clear(favorites)

	if !IsEmpty(favorites) {
		t.Errorf("期望空收藏，但有 %d 条", Len(favorites))
	}
}

// TestIsEmpty 空检查
func TestIsEmpty(t *testing.T) {
	empty := &Favorites{Commands: []string{}}
	nonEmpty := &Favorites{Commands: []string{"git"}}

	if !IsEmpty(empty) {
		t.Error("期望空收藏返回 true")
	}

	if IsEmpty(nonEmpty) {
		t.Error("期望非空收藏返回 false")
	}
}
