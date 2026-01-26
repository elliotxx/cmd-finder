package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// 系统目录黑名单 - 这些目录中的命令将被过滤
var systemDirs = map[string]bool{
	"/usr/bin":   true,
	"/bin":       true,
	"/usr/sbin":  true,
	"/sbin":      true,
	"/usr/local": true, // Linux 系统通常排除
}

// 用户安装命令的常见目录 - 这些目录中的命令会被保留
var userDirs = []string{
	"/usr/local/bin",
	"/opt/homebrew/bin",  // macOS ARM Homebrew
	"/opt/local/bin",     // MacPorts
	"/usr/local/sbin",
	"$HOME/.local/bin",
	"$HOME/.nix-profile/bin",
	"$HOME/.cargo/bin",
	"$HOME/.go/bin",
	"$HOME/.npm-global/bin",
	"$HOME/.rbenv/bin",
	"$HOME/.pyenv/bin",
	"$HOME/.env/bin",
}

// isUserCommandDir 判断目录是否是用户安装命令的目录
func isUserCommandDir(dir string) bool {
	// 展开 home 目录
	homeDir, _ := os.UserHomeDir()

	for _, d := range userDirs {
		// 展开环境变量
		expanded := strings.ReplaceAll(d, "$HOME", homeDir)
		if dir == expanded || dir == d {
			return true
		}
	}

	// 检查是否是用户 home 目录下的 bin 目录
	if strings.HasPrefix(dir, homeDir) && strings.HasSuffix(dir, "bin") {
		return true
	}

	return false
}

// CommandInfo 存储命令的详细信息
type CommandInfo struct {
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Size      int64     `json:"size"`
	Mode      string    `json:"mode"`
	Type      string    `json:"type"` // "executable", "symlink", "builtin"
	SourceDir string    `json:"source_dir"`
	ScannedAt time.Time `json:"scanned_at"`
}

// ScanResult 扫描结果
type ScanResult struct {
	Commands []CommandInfo
	Builtins []string
	Total    int
	Errors   []string
}

// isSystemDir 判断目录是否在系统黑名单中
func isSystemDir(dir string) bool {
	// 先检查通用黑名单
	if systemDirs[dir] {
		return true
	}

	// 根据平台调整
	if runtime.GOOS == "darwin" {
		// macOS: 排除 /usr 下的标准目录
		if strings.HasPrefix(dir, "/usr/bin") ||
			strings.HasPrefix(dir, "/usr/sbin") ||
			strings.HasPrefix(dir, "/sbin") {
			return true
		}
	} else if runtime.GOOS == "linux" {
		// Linux: 额外排除 /usr/local
		if strings.HasPrefix(dir, "/usr/local/bin") ||
			strings.HasPrefix(dir, "/usr/local/sbin") {
			return true
		}
	}

	return false
}

// Scan 扫描 PATH 中的用户命令（过滤系统命令）
func Scan() (*ScanResult, error) {
	result := &ScanResult{
		Commands: make([]CommandInfo, 0),
		Builtins: make([]string, 0),
		Errors:   make([]string, 0),
	}

	// 获取 shell builtins
	builtins := getShellBuiltins()
	result.Builtins = builtins

	// 获取 PATH 环境变量
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return nil, fmt.Errorf("PATH 环境变量未设置")
	}

	dirs := filepath.SplitList(pathEnv)
	seen := make(map[string]bool) // 去重
	var mu sync.Mutex

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) // 限制并发数

	for _, dir := range dirs {
		if dir == "" {
			continue
		}

		// 检查目录是否存在
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		// 跳过系统目录，只扫描用户目录
		if isSystemDir(dir) {
			continue
		}

		wg.Add(1)
		go func(scanDir string) {
			defer wg.Done()
			semaphore <- struct{}{}        // 获取信号量
			defer func() { <-semaphore }() // 释放信号量

			scanDirectory(scanDir, result, seen, &mu)
		}(dir)
	}

	wg.Wait()

	return result, nil
}

// scanDirectory 扫描单个目录
func scanDirectory(dir string, result *ScanResult, seen map[string]bool, mu *sync.Mutex) {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 跳过无法访问的文件
		}

		// 跳过目录
		if d.IsDir() {
			// 对于某些目录，不递归（如 /usr/share/man）
			if strings.Contains(path, "/share/") || strings.Contains(path, "/lib/") {
				return fs.SkipDir
			}
			return nil
		}

		// 检查文件是否可执行
		info, err := d.Info()
		if err != nil {
			return nil
		}

		mode := info.Mode()
		isExecutable := mode.Perm()&0111 != 0

		if !isExecutable && mode.Type()&fs.ModeSymlink == 0 {
			return nil
		}

		baseName := filepath.Base(path)

		// 去重
		mu.Lock()
		if seen[baseName] {
			mu.Unlock()
			return nil
		}
		seen[baseName] = true
		mu.Unlock()

		// 获取实际路径（处理符号链接）
		actualPath := path
		cmdType := "executable"

		if mode.Type()&fs.ModeSymlink != 0 {
			if realPath, err := filepath.EvalSymlinks(path); err == nil {
				actualPath = realPath
			}
			cmdType = "symlink"
		}

		// 获取文件信息
		fileInfo, err := os.Stat(actualPath)
		if err != nil {
			return nil
		}

		cmd := CommandInfo{
			Name:      baseName,
			Path:      path,
			Size:      fileInfo.Size(),
			Mode:      fileInfo.Mode().String(),
			Type:      cmdType,
			SourceDir: dir,
			ScannedAt: time.Now(),
		}

		mu.Lock()
		result.Commands = append(result.Commands, cmd)
		result.Total++
		mu.Unlock()

		return nil
	})

	if err != nil {
		mu.Lock()
		result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", dir, err))
		mu.Unlock()
	}
}

// getShellBuiltins 获取 shell 内置命令
func getShellBuiltins() []string {
	// 使用 bash 获取内置命令
	cmd := exec.Command("bash", "-c", "compgen -b")
	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}

	builtins := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]string, 0, len(builtins))

	for _, b := range builtins {
		b = strings.TrimSpace(b)
		if b != "" {
			result = append(result, b)
		}
	}

	return result
}
