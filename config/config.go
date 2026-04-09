package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config 配置结构体，存储 Gitea CLI 所需信息
type Config struct {
	GiteaURL       string `yaml:"gitea_url"`       // Gitea 服务地址
	Token          string `yaml:"token"`           // Gitea 访问令牌
	DefaultPrivate bool   `yaml:"default_private"` // 默认仓库是否私有
	LocalRepoPath  string `yaml:"local_repo_path"` // 本地裸仓存放路径
}

// LoadConfig 从 config.yaml 加载配置文件
// 如果配置文件不存在，则自动生成默认模板文件并返回错误提示用户填写
func LoadConfig() (*Config, error) {
	// 获取可执行程序目录
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("无法获取可执行程序路径: %v", err)
	}
	exeDir := filepath.Dir(exePath)
	filename := filepath.Join(exeDir, "config.yaml")

	// 配置文件不存在 → 生成默认配置文件
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		cfg := Config{
			GiteaURL:       "http://192.168.2.168:3000",
			Token:          "在这里填写你的token",
			DefaultPrivate: false,
			LocalRepoPath:  "D:/GiteaRepos", // 默认本地仓存放路径
		}
		data, _ := yaml.Marshal(cfg)
		os.WriteFile(filename, data, 0644)
		return nil, fmt.Errorf("已生成配置文件 %s，请填写后重新运行", filename)
	}

	// 读取已有配置文件
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 校验必填字段
	if cfg.GiteaURL == "" || cfg.Token == "" || cfg.Token == "在这里填写你的token" {
		return nil, fmt.Errorf("%s 未正确填写 GiteaURL 或 Token", filename)
	}

	// 本地仓路径为空则设置默认值
	if cfg.LocalRepoPath == "" {
		cfg.LocalRepoPath = "D:/GiteaRepos"
	}

	return &cfg, nil
}
