package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

const (
	defaultGitHubAPIURL = "https://api.github.com"
	localProvider       = "local"
	forgejoProvider     = "forgejo"
	githubProvider      = "github"
)

// Profile 保存一个本地、Forgejo 或 GitHub 仓库配置。
type Profile struct {
	Provider string `yaml:"provider"`
	URL      string `yaml:"url"`
	Token    string `yaml:"token"`
}

// Config 保存本地仓和远程 Profile 配置。
type Config struct {
	DefaultProfile string             `yaml:"default_profile"`
	DefaultPrivate bool               `yaml:"default_private"`
	LocalRepoPath  string             `yaml:"local_repo_path"`
	Profiles       map[string]Profile `yaml:"profiles"`

	// 以下字段只供现有远程 API 调用使用，不写入 YAML。
	ForgejoURL   string `yaml:"-"`
	Token        string `yaml:"-"`
	GitHubAPIURL string `yaml:"-"`
	GitHubToken  string `yaml:"-"`

	filename string `yaml:"-"`
}

// legacyConfig 用于一次性迁移旧版单账号配置。
type legacyConfig struct {
	ForgejoURL   string `yaml:"forgejo_url"`
	Token        string `yaml:"token"`
	GitHubAPIURL string `yaml:"github_api_url"`
	GitHubToken  string `yaml:"github_token"`
}

// LoadConfig 从可执行文件所在目录读取 config.yaml。
func LoadConfig() (*Config, error) {
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("无法获取可执行程序路径: %v", err)
	}

	filename := filepath.Join(filepath.Dir(exePath), "config.yaml")
	cfg := &Config{
		DefaultPrivate: false,
		LocalRepoPath:  defaultLocalRepoPath(),
		Profiles:       make(map[string]Profile),
		filename:       filename,
	}

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		if err := cfg.Save(); err != nil {
			return nil, err
		}
		return cfg, nil
	} else if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}
	var legacy legacyConfig
	if err := yaml.Unmarshal(data, &legacy); err == nil && len(cfg.Profiles) == 0 {
		if legacy.ForgejoURL != "" && legacy.Token != "" {
			cfg.Profiles["forgejo"] = Profile{
				Provider: forgejoProvider,
				URL:      strings.TrimRight(legacy.ForgejoURL, "/"),
				Token:    legacy.Token,
			}
			cfg.DefaultProfile = "forgejo"
		}
		if legacy.GitHubToken != "" {
			url := legacy.GitHubAPIURL
			if url == "" {
				url = defaultGitHubAPIURL
			}
			cfg.Profiles["github"] = Profile{
				Provider: githubProvider,
				URL:      strings.TrimRight(url, "/"),
				Token:    legacy.GitHubToken,
			}
			if cfg.DefaultProfile == "" {
				cfg.DefaultProfile = "github"
			}
		}
	}
	if cfg.LocalRepoPath == "" {
		cfg.LocalRepoPath = defaultLocalRepoPath()
	}
	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]Profile)
	}
	return cfg, nil
}

// Save 将配置写回 config.yaml。
func (c *Config) Save() error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("生成配置文件失败: %v", err)
	}
	if err := os.WriteFile(c.filename, data, 0600); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}
	return nil
}

// ActiveProfileConfig 返回当前默认 Profile 及可供仓库操作使用的配置。
func (c *Config) ActiveProfileConfig() (*Config, string, error) {
	if c.DefaultProfile == "" {
		return nil, "", fmt.Errorf("尚未设置默认 Profile，请先执行 conf -add 和 conf -df")
	}
	profile, ok := c.Profiles[c.DefaultProfile]
	if !ok {
		return nil, "", fmt.Errorf("默认 Profile %q 不存在", c.DefaultProfile)
	}
	if profile.Provider != localProvider && profile.Token == "" {
		return nil, "", fmt.Errorf("Profile %q 未设置 token，请执行 conf -set %s", c.DefaultProfile, c.DefaultProfile)
	}

	activeCfg := *c
	switch profile.Provider {
	case localProvider:
		if profile.URL == "" {
			return nil, "", fmt.Errorf("Profile %q 未设置本地裸仓目录", c.DefaultProfile)
		}
		activeCfg.LocalRepoPath = profile.URL
	case forgejoProvider:
		if profile.URL == "" {
			return nil, "", fmt.Errorf("Profile %q 未设置 Forgejo 地址", c.DefaultProfile)
		}
		activeCfg.ForgejoURL = strings.TrimRight(profile.URL, "/")
		activeCfg.Token = profile.Token
	case githubProvider:
		activeCfg.GitHubAPIURL = strings.TrimRight(profile.URL, "/")
		if activeCfg.GitHubAPIURL == "" {
			activeCfg.GitHubAPIURL = defaultGitHubAPIURL
		}
		activeCfg.GitHubToken = profile.Token
	default:
		return nil, "", fmt.Errorf("Profile %q 的 provider %q 无效", c.DefaultProfile, profile.Provider)
	}
	return &activeCfg, profile.Provider, nil
}

// HandleCommand 处理 conf 子命令。
func HandleCommand(cfg *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: conf <-add|-df|-set|-ls|-rm>")
	}

	switch args[0] {
	case "-add":
		return addProfile(cfg, args[1:])
	case "-df":
		return useProfile(cfg, args[1:])
	case "-set":
		return setProfile(cfg, args[1:])
	case "-ls":
		showProfiles(cfg)
		return nil
	case "-rm":
		return removeProfile(cfg, args[1:])
	default:
		return fmt.Errorf("未知 conf 子命令: %s", args[0])
	}
}

func addProfile(cfg *Config, args []string) error {
	if len(args) < 2 || (args[0] != "lc" && args[0] != "fg" && args[0] != "gh" && args[0] != "-lc" && args[0] != "-fg" && args[0] != "-gh") {
		return fmt.Errorf("用法: conf -add lc <name> <path>、conf -add fg <name> <url>，或 conf -add gh <name> [api-url]")
	}

	providerFlag, name := args[0], args[1]
	if name == "" {
		return fmt.Errorf("Profile 名称不能为空")
	}
	if _, exists := cfg.Profiles[name]; exists {
		return fmt.Errorf("Profile %q 已存在，请使用 conf -set %s 修改", name, name)
	}

	profile := Profile{}
	if providerFlag == "lc" || providerFlag == "-lc" {
		if len(args) != 3 {
			return fmt.Errorf("用法: conf -add lc <name> <path>")
		}
		profile.Provider = localProvider
		profile.URL = args[2]
	} else if providerFlag == "fg" || providerFlag == "-fg" {
		if len(args) != 3 {
			return fmt.Errorf("用法: conf -add fg <name> <url>")
		}
		profile.Provider = forgejoProvider
		profile.URL = strings.TrimRight(args[2], "/")
	} else {
		if len(args) > 3 {
			return fmt.Errorf("用法: conf -add gh <name> [api-url]")
		}
		profile.Provider = githubProvider
		profile.URL = defaultGitHubAPIURL
		if len(args) == 3 {
			profile.URL = strings.TrimRight(args[2], "/")
		}
	}

	if profile.Provider != localProvider {
		token, err := readToken("请输入 token（输入不回显）: ")
		if err != nil {
			return err
		}
		if token == "" {
			return fmt.Errorf("token 不能为空")
		}
		profile.Token = token
	}
	cfg.Profiles[name] = profile
	if cfg.DefaultProfile == "" {
		cfg.DefaultProfile = name
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("已添加 %s Profile: %s\n", providerLabel(profile.Provider), name)
	if cfg.DefaultProfile == name {
		fmt.Printf("已将 %s 设为默认 Profile\n", name)
	}
	return nil
}

func useProfile(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("用法: conf -df <name>")
	}
	if _, ok := cfg.Profiles[args[0]]; !ok {
		return fmt.Errorf("Profile %q 不存在", args[0])
	}
	cfg.DefaultProfile = args[0]
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("已将 %s 设为默认 Profile\n", args[0])
	return nil
}

func setProfile(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("用法: conf -set <name>")
	}
	profile, ok := cfg.Profiles[args[0]]
	if !ok {
		return fmt.Errorf("Profile %q 不存在", args[0])
	}

	reader := bufio.NewReader(os.Stdin)
	fieldLabel := providerLabel(profile.Provider) + " 地址"
	if profile.Provider == localProvider {
		fieldLabel = "本地裸仓目录"
	}
	fmt.Printf("%s（直接回车保留 %s）: ", fieldLabel, profile.URL)
	url, err := reader.ReadString('\n')
	if err != nil && len(url) == 0 {
		return fmt.Errorf("读取地址失败: %v", err)
	}
	url = strings.TrimSpace(url)
	if url != "" {
		if profile.Provider == localProvider {
			profile.URL = url
		} else {
			profile.URL = strings.TrimRight(url, "/")
		}
	}

	if profile.Provider != localProvider {
		token, err := readToken("请输入新 token（直接回车保留原 token）: ")
		if err != nil {
			return err
		}
		if token != "" {
			profile.Token = token
		}
	}
	cfg.Profiles[args[0]] = profile
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("已更新 Profile: %s\n", args[0])
	return nil
}

func showProfiles(cfg *Config) {
	if len(cfg.Profiles) == 0 {
		fmt.Println("尚未配置 Profile。")
		return
	}
	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Println("Profile:")
	for _, name := range names {
		profile := cfg.Profiles[name]
		defaultMark := ""
		if name == cfg.DefaultProfile {
			defaultMark = " (默认)"
		}
		fmt.Printf("  - %s%s\n    类型: %s\n    地址: %s\n", name, defaultMark, providerLabel(profile.Provider), profile.URL)
	}
}

func removeProfile(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("用法: conf -rm <name>")
	}
	if _, ok := cfg.Profiles[args[0]]; !ok {
		return fmt.Errorf("Profile %q 不存在", args[0])
	}
	delete(cfg.Profiles, args[0])
	if cfg.DefaultProfile == args[0] {
		cfg.DefaultProfile = ""
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("已删除 Profile: %s\n", args[0])
	return nil
}

func readToken(prompt string) (string, error) {
	fmt.Print(prompt)
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("当前输入不是终端，无法安全读取 token")
	}
	bytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("读取 token 失败: %v", err)
	}
	return strings.TrimSpace(string(bytes)), nil
}

func providerLabel(provider string) string {
	if provider == localProvider {
		return "本地"
	}
	if provider == githubProvider {
		return "GitHub"
	}
	return "Forgejo"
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
