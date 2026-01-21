package favorites

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Favorites 收藏夹数据结构
type Favorites struct {
	Commands []string `json:"commands"` // 命令路径列表（收藏的在前）
	Updated  int64    `json:"updated"`  // 更新时间戳
}

// Config 配置
type Config struct {
	CacheDir string // 缓存目录
}

// defaultConfig 默认配置
var defaultConfig = Config{
	CacheDir: "",
}

// SetConfig 设置配置
func SetConfig(cfg Config) {
	if cfg.CacheDir != "" {
		defaultConfig.CacheDir = cfg.CacheDir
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

// getFavoritesPath 获取收藏文件路径
func getFavoritesPath() string {
	return filepath.Join(getCacheDir(), "favorites.json")
}

// Load 从文件加载收藏
func Load() (*Favorites, error) {
	path := getFavoritesPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，返回空收藏
			return &Favorites{
				Commands: []string{},
				Updated:  time.Now().Unix(),
			}, nil
		}
		return nil, err
	}

	var favorites Favorites
	if err := json.Unmarshal(data, &favorites); err != nil {
		return nil, err
	}

	return &favorites, nil
}

// Save 保存收藏到文件
func Save(favorites *Favorites) error {
	path := getFavoritesPath()

	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	favorites.Updated = time.Now().Unix()

	data, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Add 添加命令到收藏
func Add(favorites *Favorites, commandPath string) *Favorites {
	// 检查是否已存在
	for i, cmd := range favorites.Commands {
		if cmd == commandPath {
			// 移到最前面
			if i > 0 {
				favorites.Commands = append(
					[]string{commandPath},
					append(favorites.Commands[:i], favorites.Commands[i+1:]...)...,
				)
			}
			return favorites
		}
	}

	// 添加到最前面
	favorites.Commands = append([]string{commandPath}, favorites.Commands...)
	return favorites
}

// Remove 从收藏移除命令
func Remove(favorites *Favorites, commandPath string) *Favorites {
	newCommands := make([]string, 0, len(favorites.Commands))
	for _, cmd := range favorites.Commands {
		if cmd != commandPath {
			newCommands = append(newCommands, cmd)
		}
	}
	favorites.Commands = newCommands
	return favorites
}

// Contains 检查命令是否在收藏中
func Contains(favorites *Favorites, commandPath string) bool {
	for _, cmd := range favorites.Commands {
		if cmd == commandPath {
			return true
		}
	}
	return false
}

// IsEmpty 检查收藏是否为空
func IsEmpty(favorites *Favorites) bool {
	return len(favorites.Commands) == 0
}

// Len 返回收藏数量
func Len(favorites *Favorites) int {
	return len(favorites.Commands)
}

// Clear 清空收藏
func Clear(favorites *Favorites) *Favorites {
	favorites.Commands = []string{}
	return favorites
}
