package recent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Config 配置
type Config struct {
	CacheDir string // 缓存目录
	MaxSize  int    // 最大记录数量
}

// defaultConfig 默认配置
var defaultConfig = Config{
	CacheDir: "",
	MaxSize:  20,
}

// SetConfig 设置配置
func SetConfig(cfg Config) {
	if cfg.CacheDir != "" {
		defaultConfig.CacheDir = cfg.CacheDir
	}
	if cfg.MaxSize > 0 {
		defaultConfig.MaxSize = cfg.MaxSize
	}
}

// getCacheDir 获取缓存目录
func getCacheDir() string {
	if defaultConfig.CacheDir != "" {
		return defaultConfig.CacheDir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cmdfinder")
}

// getRecentPath 获取最近使用文件路径
func getRecentPath() string {
	return filepath.Join(getCacheDir(), "recent.json")
}

// RecentUsage 最近使用数据结构
type RecentUsage struct {
	History []string `json:"history"` // 命令路径列表（最近使用的在前面）
	MaxSize int      `json:"max_size"` // 最大保存数量
	Updated int64    `json:"updated"`  // 更新时间戳
}

// Load 从文件加载最近使用记录
func Load() (*RecentUsage, error) {
	path := getRecentPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，返回空记录
			return &RecentUsage{
				History: []string{},
				MaxSize: defaultConfig.MaxSize,
				Updated: time.Now().Unix(),
			}, nil
		}
		return nil, err
	}

	var recent RecentUsage
	if err := json.Unmarshal(data, &recent); err != nil {
		return nil, err
	}

	// 确保 MaxSize 正确
	if recent.MaxSize <= 0 {
		recent.MaxSize = defaultConfig.MaxSize
	}

	return &recent, nil
}

// Save 保存最近使用记录到文件
func Save(recent *RecentUsage) error {
	path := getRecentPath()

	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	recent.Updated = time.Now().Unix()
	recent.MaxSize = defaultConfig.MaxSize

	data, err := json.MarshalIndent(recent, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Add 添加命令到最近使用（移到最前面）
func Add(recent *RecentUsage, commandPath string) *RecentUsage {
	// 检查是否已存在
	for i, cmd := range recent.History {
		if cmd == commandPath {
			// 移到最前面
			if i > 0 {
				recent.History = append(
					[]string{commandPath},
					append(recent.History[:i], recent.History[i+1:]...)...,
				)
			}
			return recent
		}
	}

	// 添加到最前面
	recent.History = append([]string{commandPath}, recent.History...)

	// 限制数量
	recent.trimToMaxSize()

	return recent
}

// trimToMaxSize 修剪到最大数量
func (r *RecentUsage) trimToMaxSize() {
	maxSize := r.MaxSize
	if maxSize <= 0 {
		maxSize = defaultConfig.MaxSize
	}

	if len(r.History) > maxSize {
		r.History = r.History[:maxSize]
	}
}

// Contains 检查命令是否在最近使用中
func Contains(recent *RecentUsage, commandPath string) bool {
	for _, cmd := range recent.History {
		if cmd == commandPath {
			return true
		}
	}
	return false
}

// IsEmpty 检查是否为空
func IsEmpty(recent *RecentUsage) bool {
	return len(recent.History) == 0
}

// Len 返回记录数量
func Len(recent *RecentUsage) int {
	return len(recent.History)
}

// Clear 清空最近使用记录
func Clear(recent *RecentUsage) *RecentUsage {
	recent.History = []string{}
	return recent
}

// GetAll 返回所有最近使用记录
func GetAll(recent *RecentUsage) []string {
	return recent.History
}
