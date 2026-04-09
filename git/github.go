package gitea

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"gitcli/config"
	"gitcli/utils"
)

func githubHeaders(token string) map[string]string {
	return map[string]string{
		"Accept":               "application/vnd.github+json",
		"Authorization":        "Bearer " + token,
		"Content-Type":         "application/json",
		"X-GitHub-Api-Version": "2022-11-28",
	}
}

func getGitHubUser(cfg *config.Config) string {
	if cfg.GitHubToken == "" {
		printInfo("错误", "github_token 未配置")
		return ""
	}

	url := strings.TrimRight(cfg.GitHubAPIURL, "/") + "/user"
	body, status, err := doRequestWithHeaders("GET", url, githubHeaders(cfg.GitHubToken), nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("获取 GitHub 用户失败: %v", err))
		return ""
	}
	if status >= 300 {
		printInfo("错误", fmt.Sprintf("获取 GitHub 用户失败 (%d)，请检查 github_token", status))
		return ""
	}

	var u struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(body, &u); err != nil {
		printInfo("错误", "解析 GitHub 用户信息失败")
		return ""
	}
	return u.Login
}

func CheckGitHubAuth(cfg *config.Config) error {
	if cfg.GitHubToken == "" {
		return fmt.Errorf("github_token 未配置")
	}

	url := strings.TrimRight(cfg.GitHubAPIURL, "/") + "/user"
	_, status, err := doRequestWithHeaders("GET", url, githubHeaders(cfg.GitHubToken), nil)
	if err != nil {
		return fmt.Errorf("连接 GitHub 失败: %v", err)
	}
	if status == 200 {
		return nil
	}
	if status == 401 || status == 403 {
		return fmt.Errorf("GitHub token 无效或权限不足")
	}
	return fmt.Errorf("GitHub 认证失败 (http %d)", status)
}

func InitGitHubRemoteRepo(args []string, cfg *config.Config) {
	if len(args) < 2 {
		printInfo("用法", "init -rt -gh <仓库名> <描述> [private]")
		return
	}
	name := args[0]
	desc := args[1]
	private := cfg.DefaultPrivate
	if len(args) >= 3 {
		private = args[2] == "true"
	}

	if err := CheckGitHubAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("GitHub 仓库创建失败: %v", err))
		return
	}
	if utils.IsGitRepo(".") {
		printInfo("提示", "当前目录已经是 Git 仓库，停止初始化")
		return
	}

	readmeContent := fmt.Sprintf("# %s\n\n%s\n", name, desc)
	if runtime.GOOS == "windows" {
		readmeContent = strings.ReplaceAll(readmeContent, "\n", "\r\n")
	}
	if err := os.WriteFile("README.md", []byte(readmeContent), 0644); err != nil {
		printInfo("错误", fmt.Sprintf("写入 README.md 失败: %v", err))
		return
	}

	repo, err := createGitHubRepo(name, desc, private, cfg, false)
	if err != nil {
		printInfo("错误", err.Error())
		return
	}

	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init 失败: %s %v", string(out), err))
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("git", "config", "core.autocrlf", "true").Run()
	}
	_, _ = exec.Command("git", "branch", "-M", "main").CombinedOutput()
	if out, err := exec.Command("git", "remote", "add", "origin", repo.CloneURL).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("添加 GitHub 远程失败: %s %v", string(out), err))
		return
	}

	printNextStep(
		"git add .",
		`git commit -m "初始化项目"`,
		"git push -u origin main",
	)
}

func CreateGitHubRemoteOnly(args []string, cfg *config.Config) {
	if len(args) < 2 {
		printInfo("用法", "new -rt -gh <仓库名> <描述> [private]")
		return
	}
	name := args[0]
	desc := args[1]
	private := cfg.DefaultPrivate
	if len(args) >= 3 {
		private = args[2] == "true"
	}

	if err := CheckGitHubAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("GitHub 仓库创建失败: %v", err))
		return
	}

	if _, err := createGitHubRepo(name, desc, private, cfg, true); err != nil {
		printInfo("错误", err.Error())
	}
}

func createGitHubRepo(name, desc string, private bool, cfg *config.Config, showNextStep bool) (*RepoResponse, error) {
	repo := RepoRequest{
		Name:        name,
		Description: desc,
		Private:     private,
		AutoInit:    false,
	}
	data, _ := json.Marshal(repo)
	url := strings.TrimRight(cfg.GitHubAPIURL, "/") + "/user/repos"
	body, status, err := doRequestWithHeaders("POST", url, githubHeaders(cfg.GitHubToken), data)
	if err != nil {
		return nil, fmt.Errorf("GitHub 仓库创建失败: %v", err)
	}
	if status >= 300 {
		return nil, fmt.Errorf("GitHub 仓库创建失败 (%d): %s", status, string(body))
	}

	var result RepoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析 GitHub 仓库响应失败: %v", err)
	}

	printSuccess("GitHub 仓库创建成功", result.FullName)
	printInfo("仓库地址",
		fmt.Sprintf("SSH : %s", result.SSHURL),
		fmt.Sprintf("HTTP: %s", result.CloneURL),
		fmt.Sprintf("WEB : %s", result.HTMLURL),
	)
	if showNextStep {
		printNextStep("可在现有本地仓执行: git remote add origin " + result.CloneURL)
	}

	return &result, nil
}

func DeleteGitHubRepo(cfg *config.Config, args []string) {
	if len(args) < 1 {
		printInfo("用法", "rm -rt -gh <仓库名>")
		return
	}

	user := getGitHubUser(cfg)
	if user == "" {
		return
	}

	url := fmt.Sprintf("%s/repos/%s/%s", strings.TrimRight(cfg.GitHubAPIURL, "/"), user, args[0])
	_, status, err := doRequestWithHeaders("DELETE", url, githubHeaders(cfg.GitHubToken), nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("GitHub 请求失败: %v", err))
		return
	}
	if status >= 200 && status < 300 {
		printSuccess("删除 GitHub 远程仓成功")
		return
	}
	printInfo("错误", fmt.Sprintf("删除 GitHub 远程仓失败 (%d)", status))
}

func ListGitHubRepos(cfg *config.Config) {
	if err := CheckGitHubAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("获取 GitHub 仓库失败: %v", err))
		return
	}

	url := strings.TrimRight(cfg.GitHubAPIURL, "/") + "/user/repos"
	body, status, err := doRequestWithHeaders("GET", url, githubHeaders(cfg.GitHubToken), nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("GitHub 请求失败: %v", err))
		return
	}
	if status >= 300 {
		printInfo("错误", fmt.Sprintf("获取 GitHub 仓库失败 (%d)", status))
		return
	}

	var repos []RepoResponse
	if err := json.Unmarshal(body, &repos); err != nil {
		printInfo("错误", fmt.Sprintf("解析 GitHub 仓库列表失败: %v", err))
		return
	}

	printInfo("GitHub 仓库列表")
	for _, repo := range repos {
		fmt.Printf("   - %s\n     SSH : %s\n     HTTP: %s\n", repo.FullName, repo.SSHURL, repo.CloneURL)
	}
	fmt.Println()
}
