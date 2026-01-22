package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/elliotxx/cmd-finder/internal/scanner"
)

// TestNewCache_CreatesCacheDirectory 测试创建缓存目录
func TestNewCache_CreatesCacheDirectory(t *testing.T) {
	// 设置测试 HOME 目录
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, err := NewCache()
	if err != nil {
		t.Fatalf("NewCache() failed: %v", err)
	}

	if c == nil {
		t.Fatal("expected non-nil cache")
	}

	// 验证缓存目录存在
	cacheDirPath := filepath.Join(tmpHome, ".cmdfinder")
	if _, err := os.Stat(cacheDirPath); os.IsNotExist(err) {
		t.Errorf("expected cache directory %s to exist", cacheDirPath)
	}

	// 验证缓存路径
	if !filepath.IsAbs(c.GetCachePath()) {
		t.Errorf("expected absolute cache path, got %s", c.GetCachePath())
	}
}

// TestLoad_FileNotFound_ReturnsNil 测试缓存文件不存在时返回 nil
func TestLoad_FileNotFound_ReturnsNil(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	data, err := c.Load()
	if err != nil {
		t.Fatalf("Load() should not error when file doesn't exist, got: %v", err)
	}

	if data != nil {
		t.Error("expected nil data when cache file doesn't exist")
	}
}

// TestSaveAndLoad_Roundtrip 测试保存和加载缓存
func TestSaveAndLoad_Roundtrip(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 创建测试数据
	commands := []scanner.CommandInfo{
		{
			Name:      "test1",
			Path:      "/usr/bin/test1",
			Size:      1024,
			Mode:      "-rwxr-xr-x",
			Type:      "executable",
			SourceDir: "/usr/bin",
			ScannedAt: time.Now(),
		},
		{
			Name:      "test2",
			Path:      "/usr/local/bin/test2",
			Size:      2048,
			Mode:      "-rwxr-xr-x",
			Type:      "symlink",
			SourceDir: "/usr/local/bin",
			ScannedAt: time.Now(),
		},
	}
	builtins := []string{"echo", "cd", "pwd"}

	// 保存缓存
	err := c.Save(commands, builtins)
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	// 验证缓存文件存在
	cachePath := c.GetCachePath()
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Errorf("expected cache file to exist at %s", cachePath)
	}

	// 加载缓存
	loadedData, err := c.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if loadedData == nil {
		t.Fatal("expected non-nil loaded data")
	}

	// 验证版本
	if loadedData.Version != cacheVersion {
		t.Errorf("expected version %d, got %d", cacheVersion, loadedData.Version)
	}

	// 验证命令数量
	if len(loadedData.Commands) != len(commands) {
		t.Errorf("expected %d commands, got %d", len(commands), len(loadedData.Commands))
	}

	// 验证命令内容
	for i, cmd := range loadedData.Commands {
		if cmd.Name != commands[i].Name {
			t.Errorf("command %d: expected name %s, got %s", i, commands[i].Name, cmd.Name)
		}
		if cmd.Path != commands[i].Path {
			t.Errorf("command %d: expected path %s, got %s", i, commands[i].Path, cmd.Path)
		}
		if cmd.Type != commands[i].Type {
			t.Errorf("command %d: expected type %s, got %s", i, commands[i].Type, cmd.Type)
		}
	}

	// 验证内置命令
	if len(loadedData.Builtins) != len(builtins) {
		t.Errorf("expected %d builtins, got %d", len(builtins), len(loadedData.Builtins))
	}
}

// TestLoad_CorruptedJSON_ReturnsNil 测试损坏的 JSON 返回 nil
func TestLoad_CorruptedJSON_ReturnsNil(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 写入损坏的 JSON
	cachePath := c.GetCachePath()
	if err := os.WriteFile(cachePath, []byte("invalid json"), 0644); err != nil {
		t.Fatalf("failed to write corrupted cache: %v", err)
	}

	// 尝试加载
	data, err := c.Load()
	if err == nil {
		t.Error("expected error when loading corrupted JSON")
	}

	if data != nil {
		t.Error("expected nil data when JSON is corrupted")
	}
}

// TestLoad_WrongVersion_ReturnsNil 测试版本不匹配返回 nil
func TestLoad_WrongVersion_ReturnsNil(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()
	cachePath := c.GetCachePath()

	// 创建错误版本的数据
	wrongData := map[string]interface{}{
		"version":    999, // 错误的版本
		"scanned_at": time.Now().Format(time.RFC3339),
		"commands":   []scanner.CommandInfo{},
		"builtins":   []string{},
	}

	jsonData, _ := json.Marshal(wrongData)
	if err := os.WriteFile(cachePath, jsonData, 0644); err != nil {
		t.Fatalf("failed to write cache: %v", err)
	}

	// 尝试加载
	data, err := c.Load()
	if err != nil {
		t.Fatalf("Load() should not error on wrong version, got: %v", err)
	}

	if data != nil {
		t.Error("expected nil data when version doesn't match")
	}
}

// TestClear_RemovesCacheFile 测试清除缓存文件
func TestClear_RemovesCacheFile(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 创建缓存文件
	commands := []scanner.CommandInfo{
		{Name: "test", Path: "/usr/bin/test", Type: "executable"},
	}
	c.Save(commands, []string{})

	// 验证文件存在
	cachePath := c.GetCachePath()
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Fatal("expected cache file to exist before clear")
	}

	// 清除缓存
	err := c.Clear()
	if err != nil {
		t.Fatalf("Clear() failed: %v", err)
	}

	// 验证文件被删除
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Error("expected cache file to be deleted after clear")
	}
}

// TestExists_ReturnsCorrectStatus 测试存在性检查
func TestExists_ReturnsCorrectStatus(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 初始状态应该不存在
	if c.Exists() {
		t.Error("expected cache to not exist initially")
	}

	// 保存后应该存在
	commands := []scanner.CommandInfo{
		{Name: "test", Path: "/usr/bin/test", Type: "executable"},
	}
	c.Save(commands, []string{})

	if !c.Exists() {
		t.Error("expected cache to exist after saving")
	}

	// 清除后应该不存在
	c.Clear()

	if c.Exists() {
		t.Error("expected cache to not exist after clearing")
	}
}

// TestGetScannedAt_ReturnsTime 测试获取扫描时间
func TestGetScannedAt_ReturnsTime(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 初始状态应该返回零值
	if !c.GetScannedAt().IsZero() {
		t.Error("expected zero time initially")
	}

	// 保存缓存
	expectedTime := time.Now()
	commands := []scanner.CommandInfo{
		{Name: "test", Path: "/usr/bin/test", Type: "executable", ScannedAt: expectedTime},
	}
	c.Save(commands, []string{})

	// 加载后应该能获取到时间
	c.Load()
	scannedAt := c.GetScannedAt()

	if scannedAt.IsZero() {
		t.Error("expected non-zero time after loading cache")
	}

	// 验证时间在合理范围内（允许 1 秒误差）
	diff := scannedAt.Sub(expectedTime)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Second {
		t.Errorf("expected time close to %v, got %v (diff: %v)", expectedTime, scannedAt, diff)
	}
}

// TestSave_OverwritesExisting 测试覆盖已存在的缓存
func TestSave_OverwritesExisting(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	// 保存第一组数据
	commands1 := []scanner.CommandInfo{
		{Name: "test1", Path: "/usr/bin/test1", Type: "executable"},
	}
	c.Save(commands1, []string{"echo"})

	// 保存第二组数据
	commands2 := []scanner.CommandInfo{
		{Name: "test2", Path: "/usr/bin/test2", Type: "executable"},
	}
	c.Save(commands2, []string{"cd"})

	// 加载并验证是第二组数据
	data, _ := c.Load()

	if len(data.Commands) != 1 {
		t.Errorf("expected 1 command, got %d", len(data.Commands))
	}

	if data.Commands[0].Name != "test2" {
		t.Errorf("expected command name 'test2', got '%s'", data.Commands[0].Name)
	}

	if len(data.Builtins) != 1 {
		t.Errorf("expected 1 builtin, got %d", len(data.Builtins))
	}

	if data.Builtins[0] != "cd" {
		t.Errorf("expected builtin 'cd', got '%s'", data.Builtins[0])
	}
}

// TestSave_EmptyCommandList 测试保存空的命令列表
func TestSave_EmptyCommandList(t *testing.T) {
	tmpHome := t.TempDir()
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)
	os.Setenv("HOME", tmpHome)

	c, _ := NewCache()

	err := c.Save([]scanner.CommandInfo{}, []string{})
	if err != nil {
		t.Fatalf("Save() with empty data failed: %v", err)
	}

	// 验证可以加载
	data, err := c.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if len(data.Commands) != 0 {
		t.Errorf("expected 0 commands, got %d", len(data.Commands))
	}

	if len(data.Builtins) != 0 {
		t.Errorf("expected 0 builtins, got %d", len(data.Builtins))
	}
}
