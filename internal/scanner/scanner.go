package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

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

// Scan 扫描 PATH 中的所有命令（同步）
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
