package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

const (
	defaultForgejoURL   = "http://192.168.2.168:3000"
	defaultGitHubAPIURL = "https://api.github.com"
	placeholderToken    = "在这里填写你的 token"
	placeholderGHSToken = "在这里填写你的 GitHub Token"
)

// Config 保存本地仓、Forgejo 和 GitHub 的配置。
type Config struct {
	ForgejoURL     string `yaml:"forgejo_url"`
	Token          string `yaml:"token"`
	GitHubAPIURL   string `yaml:"github_api_url"`
	GitHubToken    string `yaml:"github_token"`
	DefaultPrivate bool   `yaml:"default_private"`
	LocalRepoPath  string `yaml:"local_repo_path"`
}

// LoadConfig 从可执行文件所在目录读取 config.yaml。
func LoadConfig() (*Config, error) {
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("无法获取可执行程序路径: %v", err)
	}

	exeDir := filepath.Dir(exePath)
	filename := filepath.Join(exeDir, "config.yaml")
	defaultLocalRepoDir := defaultLocalRepoPath()

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		cfg := Config{
			ForgejoURL:     defaultForgejoURL,
			Token:          placeholderToken,
			GitHubAPIURL:   defaultGitHubAPIURL,
			GitHubToken:    placeholderGHSToken,
			DefaultPrivate: false,
			LocalRepoPath:  defaultLocalRepoDir,
		}
		data, _ := yaml.Marshal(cfg)
		_ = os.WriteFile(filename, data, 0644)
		return nil, fmt.Errorf("已生成配置文件 %s，请填写后重新运行", filename)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	if cfg.ForgejoURL == "" || cfg.Token == "" || cfg.Token == placeholderToken {
		return nil, fmt.Errorf("%s 未正确填写 forgejo_url 或 token", filename)
	}
	if cfg.LocalRepoPath == "" {
		cfg.LocalRepoPath = defaultLocalRepoDir
	}
	if cfg.GitHubAPIURL == "" {
		cfg.GitHubAPIURL = defaultGitHubAPIURL
	}

	return &cfg, nil
}

func defaultLocalRepoPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		switch runtime.GOOS {
		case "windows":
			return `D:/GiteaRepos`
		case "darwin":
			return `/Users/Shared/gitea_repos`
		default:
			return `/tmp/gitea_repos`
		}
	}

	return filepath.Join(home, "gitea_repos")
}
