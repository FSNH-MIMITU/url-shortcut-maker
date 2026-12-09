package core

import (
	"os"
	"path/filepath"
	"strings"
)

// Config 是保存到磁盘的少量用户偏好。
type Config struct {
	Language string
}

// ConfigPath 返回配置文件路径 %LOCALAPPDATA%\QuickLinkMaker\config.ini。
func ConfigPath() (string, error) {
	dir, err := appDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.ini"), nil
}

// LoadConfig 读取配置；文件不存在或格式异常时返回零值，不报错。
func LoadConfig() Config {
	var cfg Config
	path, err := ConfigPath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(key), "language") {
			cfg.Language = strings.TrimSpace(value)
		}
	}
	return cfg
}

// SaveConfig 覆盖写入配置文件。
func SaveConfig(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("language="+cfg.Language+"\n"), 0o644)
}
