package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestScan_EmptyPATH_ReturnsError 测试空 PATH 环境变量
func TestScan_EmptyPATH_ReturnsError(t *testing.T) {
	// 保存原始 PATH
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	// 设置空 PATH
	os.Unsetenv("PATH")

	_, err := Scan()
	if err == nil {
		t.Error("expected error when PATH is empty, got nil")
	}
	if !strings.Contains(err.Error(), "PATH") {
		t.Errorf("expected error to mention PATH, got: %v", err)
	}
}

// TestScan_WithValidPATH_ReturnsCommands 测试有效 PATH
func TestScan_WithValidPATH_ReturnsCommands(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	// 创建临时测试目录
	tmpDir := t.TempDir()

	// 创建一些测试可执行文件
	exes := []string{"test1", "test2", "test3"}
	for _, name := range exes {
		path := filepath.Join(tmpDir, name)
		content := "#!/bin/sh\necho test\n"
		if err := os.WriteFile(path, []byte(content), 0755); err != nil {
			t.Fatalf("failed to create test executable: %v", err)
		}
	}

	// 设置 PATH 为测试目录
	os.Setenv("PATH", tmpDir)

	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if len(result.Commands) == 0 {
		t.Error("expected at least one command, got none")
	}

	// 验证命令名
	commandNames := make(map[string]bool)
	for _, cmd := range result.Commands {
		commandNames[cmd.Name] = true
	}

	for _, expected := range exes {
		if !commandNames[expected] {
			t.Errorf("expected to find command %s", expected)
		}
	}
}

// TestScan_DeduplicatesCommands 测试命令去重
func TestScan_DeduplicatesCommands(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	// 创建两个测试目录，包含同名的可执行文件
	tmpDir1 := t.TempDir()
	tmpDir2 := t.TempDir()

	// 在两个目录中创建同名的可执行文件
	exeName := "duplicate"
	for _, dir := range []string{tmpDir1, tmpDir2} {
		path := filepath.Join(dir, exeName)
		content := "#!/bin/sh\necho test\n"
		if err := os.WriteFile(path, []byte(content), 0755); err != nil {
			t.Fatalf("failed to create test executable: %v", err)
		}
	}

	// 设置 PATH 包含两个目录
	os.Setenv("PATH", tmpDir1+":"+tmpDir2)

	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	// 统计同名命令的数量
	count := 0
	for _, cmd := range result.Commands {
		if cmd.Name == exeName {
			count++
		}
	}

	if count != 1 {
		t.Errorf("expected 1 instance of %s, got %d", exeName, count)
	}
}

// TestScan_IncludesShellBuiltins 测试包含 shell 内置命令
func TestScan_IncludesShellBuiltins(t *testing.T) {
	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if len(result.Builtins) == 0 {
		t.Error("expected shell builtins, got none")
	}

	// 检查常见的内置命令
	commonBuiltins := []string{"echo", "cd", "pwd", "true", "false"}
	builtinMap := make(map[string]bool)
	for _, b := range result.Builtins {
		builtinMap[b] = true
	}

	found := false
	for _, expected := range commonBuiltins {
		if builtinMap[expected] {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("expected to find at least one common builtin in %v", result.Builtins)
	}
}

// TestCommandInfo_FieldsSetCorrectly 测试命令信息字段正确设置
func TestCommandInfo_FieldsSetCorrectly(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	tmpDir := t.TempDir()
	exeName := "testexe"
	exePath := filepath.Join(tmpDir, exeName)

	content := "#!/bin/sh\necho test\n"
	if err := os.WriteFile(exePath, []byte(content), 0755); err != nil {
		t.Fatalf("failed to create test executable: %v", err)
	}

	os.Setenv("PATH", tmpDir)

	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if len(result.Commands) == 0 {
		t.Fatal("expected at least one command")
	}

	cmd := result.Commands[0]

	if cmd.Name != exeName {
		t.Errorf("expected name %s, got %s", exeName, cmd.Name)
	}

	if cmd.Path != exePath {
		t.Errorf("expected path %s, got %s", exePath, cmd.Path)
	}

	if cmd.SourceDir != tmpDir {
		t.Errorf("expected source dir %s, got %s", tmpDir, cmd.SourceDir)
	}

	if cmd.Type != "executable" {
		t.Errorf("expected type 'executable', got '%s'", cmd.Type)
	}

	if cmd.Size == 0 {
		t.Error("expected non-zero size")
	}

	if cmd.Mode == "" {
		t.Error("expected mode to be set")
	}

	if cmd.ScannedAt.IsZero() {
		t.Error("expected ScannedAt to be set")
	}

	// 验证扫描时间在合理范围内（最近 1 分钟内）
	if time.Since(cmd.ScannedAt) > time.Minute {
		t.Error("ScannedAt time seems too old")
	}
}

// TestScan_SymlinkHandling 测试符号链接处理
func TestScan_SymlinkHandling(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	tmpDir := t.TempDir()

	// 创建真实的可执行文件
	realExe := filepath.Join(tmpDir, "real_exe")
	content := "#!/bin/sh\necho test\n"
	if err := os.WriteFile(realExe, []byte(content), 0755); err != nil {
		t.Fatalf("failed to create real executable: %v", err)
	}

	// 创建符号链接
	symlinkPath := filepath.Join(tmpDir, "symlink_exe")
	if err := os.Symlink(realExe, symlinkPath); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}

	os.Setenv("PATH", tmpDir)

	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	// 查找符号链接命令
	var symlinkCmd *CommandInfo
	for i := range result.Commands {
		if result.Commands[i].Name == "symlink_exe" {
			symlinkCmd = &result.Commands[i]
			break
		}
	}

	if symlinkCmd == nil {
		t.Fatal("expected to find symlink command")
	}

	if symlinkCmd.Type != "symlink" {
		t.Errorf("expected type 'symlink', got '%s'", symlinkCmd.Type)
	}
}

// TestScan_NonExecutableFilesIgnored 测试非可执行文件被忽略
func TestScan_NonExecutableFilesIgnored(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	tmpDir := t.TempDir()

	// 创建非可执行文件
	nonExe := filepath.Join(tmpDir, "non_executable")
	if err := os.WriteFile(nonExe, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create non-executable file: %v", err)
	}

	// 创建可执行文件
	exe := filepath.Join(tmpDir, "executable")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create executable: %v", err)
	}

	os.Setenv("PATH", tmpDir)

	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	// 应该只找到可执行文件
	for _, cmd := range result.Commands {
		if cmd.Name == "non_executable" {
			t.Error("expected non-executable file to be ignored")
		}
	}

	// 应该找到可执行文件
	foundExe := false
	for _, cmd := range result.Commands {
		if cmd.Name == "executable" {
			foundExe = true
			break
		}
	}

	if !foundExe {
		t.Error("expected to find executable file")
	}
}

// TestScan_NonExistentDirectoryIgnored 测试不存在的目录被忽略
func TestScan_NonExistentDirectoryIgnored(t *testing.T) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	tmpDir := t.TempDir()

	// 创建可执行文件
	exe := filepath.Join(tmpDir, "test")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create executable: %v", err)
	}

	// 设置 PATH 包含不存在的目录
	os.Setenv("PATH", tmpDir+":/nonexistent/directory/that/does/not/exist")

	// 应该成功，只是忽略不存在的目录
	result, err := Scan()
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if len(result.Commands) == 0 {
		t.Error("expected to find commands despite non-existent directory in PATH")
	}
}

// BenchmarkScan 性能基准测试
func BenchmarkScan(b *testing.B) {
	originalPath := os.Getenv("PATH")
	defer os.Setenv("PATH", originalPath)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Scan()
	}
}
