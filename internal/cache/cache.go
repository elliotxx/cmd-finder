package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/elliotxx/cmd-finder/internal/scanner"
)

const (
	cacheDir      = ".cmdfinder"
	cacheFile     = "cache.json"
	cacheVersion  = 1
	maxCacheAge   = 24 * time.Hour // 缓存最大有效期
)

var (
	// 用于测试的缓存路径覆盖
	testCacheDir string
)

// SetTestCacheDir 设置测试用的缓存目录（仅用于测试）
func SetTestCacheDir(dir string) {
	testCacheDir = dir
}

// ResetTestCacheDir 重置测试缓存目录设置
func ResetTestCacheDir() {
	testCacheDir = ""
}

// CacheData 缓存数据结构
type CacheData struct {
	Version   int                    `json:"version"`
	ScannedAt time.Time              `json:"scanned_at"`
	Commands  []scanner.CommandInfo  `json:"commands"`
	Builtins  []string               `json:"builtins"`
	Theme     string                 `json:"theme"`
}

// Cache 缓存管理器
type Cache struct {
	cachePath string
	data      *CacheData
}

// NewCache 创建新的缓存管理器
func NewCache() (*Cache, error) {
	var cacheDirPath string

	if testCacheDir != "" {
		// 测试模式：使用指定目录
		cacheDirPath = testCacheDir
	} else {
		// 正常模式：使用用户主目录
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("获取用户主目录失败: %w", err)
		}
		cacheDirPath = filepath.Join(homeDir, cacheDir)
	}

	// 创建缓存目录
	if err := os.MkdirAll(cacheDirPath, 0755); err != nil {
		return nil, fmt.Errorf("创建缓存目录失败: %w", err)
	}

	return &Cache{
		cachePath: filepath.Join(cacheDirPath, cacheFile),
	}, nil
}

// Load 加载缓存
func (c *Cache) Load() (*CacheData, error) {
	// 检查缓存文件是否存在
	if _, err := os.Stat(c.cachePath); os.IsNotExist(err) {
		return nil, nil // 缓存不存在，不是错误
	}

	// 读取缓存文件
	data, err := os.ReadFile(c.cachePath)
	if err != nil {
		return nil, fmt.Errorf("读取缓存文件失败: %w", err)
	}

	// 解析 JSON
	var cacheData CacheData
	if err := json.Unmarshal(data, &cacheData); err != nil {
		return nil, fmt.Errorf("解析缓存文件失败: %w", err)
	}

	// 检查版本
	if cacheData.Version != cacheVersion {
		return nil, nil // 版本不匹配，忽略缓存
	}

	// 检查缓存是否过期
	if time.Since(cacheData.ScannedAt) > maxCacheAge {
		return nil, nil // 缓存过期
	}

	c.data = &cacheData
	return &cacheData, nil
}

// Save 保存缓存
func (c *Cache) Save(commands []scanner.CommandInfo, builtins []string) error {
	cacheData := CacheData{
		Version:   cacheVersion,
		ScannedAt: time.Now(),
		Commands:  commands,
		Builtins:  builtins,
	}

	// 如果已有缓存数据，保留主题设置
	if c.data != nil && c.data.Theme != "" {
		cacheData.Theme = c.data.Theme
	}

	return c.saveData(cacheData)
}

// SaveTheme 保存主题设置
func (c *Cache) SaveTheme(theme string) error {
	cacheData := CacheData{
		Version:   cacheVersion,
		ScannedAt: time.Now(),
	}

	// 如果已有缓存数据，保留命令信息
	if c.data != nil {
		cacheData.Commands = c.data.Commands
		cacheData.Builtins = c.data.Builtins
		cacheData.ScannedAt = c.data.ScannedAt
	}

	cacheData.Theme = theme
	return c.saveData(cacheData)
}

// saveData 内部保存函数
func (c *Cache) saveData(cacheData CacheData) error {
	// 序列化为 JSON
	data, err := json.MarshalIndent(cacheData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化缓存数据失败: %w", err)
	}

	// 写入临时文件
	tmpPath := c.cachePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("写入临时缓存文件失败: %w", err)
	}

	// 原子性重命名
	if err := os.Rename(tmpPath, c.cachePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("保存缓存文件失败: %w", err)
	}

	c.data = &cacheData
	return nil
}

// Clear 清除缓存
func (c *Cache) Clear() error {
	if err := os.Remove(c.cachePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清除缓存失败: %w", err)
	}
	c.data = nil
	return nil
}

// Exists 检查缓存是否存在且有效
func (c *Cache) Exists() bool {
	data, err := c.Load()
	return err == nil && data != nil
}

// GetScannedAt 获取缓存扫描时间
func (c *Cache) GetScannedAt() time.Time {
	if c.data != nil {
		return c.data.ScannedAt
	}
	return time.Time{}
}

// GetCachePath 获取缓存文件路径
func (c *Cache) GetCachePath() string {
	return c.cachePath
}

// GetTheme 获取主题设置
func (c *Cache) GetTheme() string {
	if c.data != nil {
		return c.data.Theme
	}
	return ""
}

// GetEffectiveTheme 获取实际应用的主题
// 如果配置为 "auto"，则使用自动检测
func (c *Cache) GetEffectiveTheme() string {
	configuredTheme := c.GetTheme()

	// 如果配置了具体主题，直接返回
	if configuredTheme == "light" || configuredTheme == "dark" {
		return configuredTheme
	}

	// 如果配置为 "auto" 或未配置，进行自动检测
	if configuredTheme == "auto" || configuredTheme == "" {
		// TODO: 调用 styles.DetectThemeFromTerminal() 进行检测
		// 目前返回默认暗色主题
		return "dark"
	}

	return "dark"
}
