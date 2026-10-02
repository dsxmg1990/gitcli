package gitea

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gitcli/config"
	"gitcli/utils"
)

// RepoRequest 用于创建远程仓库的请求参数。
type RepoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Private     bool   `json:"private"`
	AutoInit    bool   `json:"auto_init"`
}

// RepoResponse 表示远程仓库的核心返回字段。
type RepoResponse struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	SSHURL   string `json:"ssh_url"`
	CloneURL string `json:"clone_url"`
	HTMLURL  string `json:"html_url"`
}

func printSuccess(title string, messages ...string) {
	fmt.Printf("✅ %s\n", title)
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

func printInfo(title string, messages ...string) {
	fmt.Printf("ℹ️ %s\n", title)
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

func printNextStep(messages ...string) {
	fmt.Println("下一步操作:")
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

// InitLocalRepo 初始化当前目录并关联本地裸仓。
func InitLocalRepo(args []string, cfg *config.Config) {
	if len(args) < 1 {
		printInfo("用法", "init -lc <仓库名>")
		return
	}
	name := args[0]
	localPath := filepath.Join(cfg.LocalRepoPath, name+".git")

	if utils.IsGitRepo(".") || dirExists(localPath) {
		printInfo("提示", "当前目录已经是 Git 仓库，或目标本地裸仓已存在，已停止操作")
		return
	}

	if err := os.MkdirAll(localPath, 0755); err != nil {
		printInfo("错误", fmt.Sprintf("创建目录失败: %v", err))
		return
	}
	if out, err := exec.Command("git", "init", "--bare", localPath).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init --bare 失败: %s %v", string(out), err))
		return
	}
	printSuccess("本地裸仓创建成功", localPath)

	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init 失败: %s %v", string(out), err))
		return
	}
	if err := ensureReadmeFile(name, ""); err != nil {
		printInfo("错误", fmt.Sprintf("处理 README.md 失败: %v", err))
		return
	}
	if err := ensureGitignoreFile(); err != nil {
		printInfo("错误", fmt.Sprintf("处理 .gitignore 失败: %v", err))
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("git", "config", "core.autocrlf", "true").Run()
	}
	_, _ = exec.Command("git", "branch", "-M", "main").CombinedOutput()

	if out, err := exec.Command("git", "remote", "add", "origin", localPath).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("添加远程失败: %s %v", string(out), err))
		return
	}

	printSuccess("已关联本地远程仓库", localPath)
	printNextStep(
		"git add .",
		`git commit -m "初始化项目"`,
		"git push -u origin main",
	)
}

// InitRemoteRepo 初始化当前目录并关联 Forgejo 远程仓。
func InitRemoteRepo(args []string, cfg *config.Config) {
	if len(args) < 2 {
		printInfo("用法", "init -rt <仓库名> <描述> [private]")
		return
	}
	name := args[0]
	desc := args[1]
	private := cfg.DefaultPrivate
	if len(args) >= 3 {
		private = args[2] == "true"
	}

	if err := CheckAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("远程仓库创建失败: %v", err))
		return
	}
	if utils.IsGitRepo(".") {
		printInfo("提示", "当前目录已经是 Git 仓库，已停止初始化")
		return
	}
	if err := ensureReadmeFile(name, desc); err != nil {
		printInfo("错误", fmt.Sprintf("处理 README.md 失败: %v", err))
		return
	}

	if err := ensureGitignoreFile(); err != nil {
		printInfo("错误", fmt.Sprintf("处理 .gitignore 失败: %v", err))
		return
	}

	repo := RepoRequest{Name: name, Description: desc, Private: private, AutoInit: false}
	data, _ := json.Marshal(repo)
	url := fmt.Sprintf("%s/api/v1/user/repos", cfg.ForgejoURL)
	body, status, err := doRequest("POST", url, cfg.Token, data)
	if err != nil || status >= 300 {
		printInfo("错误", fmt.Sprintf("创建远程仓库失败 (%d): %s", status, string(body)))
		return
	}

	var result RepoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		printInfo("错误", fmt.Sprintf("解析远程仓库响应失败: %v", err))
		return
	}

	printSuccess("远程仓库创建成功", result.FullName)
	printInfo("仓库地址",
		fmt.Sprintf("SSH : %s", result.SSHURL),
		fmt.Sprintf("HTTP: %s", result.CloneURL),
		fmt.Sprintf("WEB : %s", result.HTMLURL),
	)

	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init 失败: %s %v", string(out), err))
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("git", "config", "core.autocrlf", "true").Run()
	}
	_, _ = exec.Command("git", "branch", "-M", "main").CombinedOutput()
	if out, err := exec.Command("git", "remote", "add", "origin", result.CloneURL).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("添加远程失败: %s %v", string(out), err))
		return
	}

	printNextStep(
		"git add .",
		`git commit -m "初始化项目"`,
		"git push -u origin main",
	)
}

// CreateLocalBare 仅创建本地裸仓。
func CreateLocalBare(args []string, cfg *config.Config) {
	if len(args) < 1 {
		printInfo("用法", "new -lc <仓库名>")
		return
	}
	name := args[0]
	localPath := filepath.Join(cfg.LocalRepoPath, name+".git")

	if dirExists(localPath) {
		printInfo("提示", "本地裸仓已存在: "+localPath)
		return
	}

	if err := os.MkdirAll(localPath, 0755); err != nil {
		printInfo("错误", fmt.Sprintf("创建目录失败: %v", err))
		return
	}
	if out, err := exec.Command("git", "init", "--bare", localPath).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init --bare 失败: %s %v", string(out), err))
		return
	}

	printSuccess("本地裸仓创建成功", localPath)
	printNextStep("可在现有本地仓执行: git remote add origin " + localPath)
}

// CreateRemoteOnly 仅创建 Forgejo 远程仓。
func CreateRemoteOnly(args []string, cfg *config.Config) {
	if len(args) < 2 {
		printInfo("用法", "new -rt <仓库名> <描述> [private]")
		return
	}
	name := args[0]
	desc := args[1]
	private := cfg.DefaultPrivate
	if len(args) >= 3 {
		private = args[2] == "true"
	}

	if err := CheckAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("远程仓库创建失败: %v", err))
		return
	}

	repo := RepoRequest{Name: name, Description: desc, Private: private, AutoInit: false}
	data, _ := json.Marshal(repo)
	url := fmt.Sprintf("%s/api/v1/user/repos", cfg.ForgejoURL)
	body, status, err := doRequest("POST", url, cfg.Token, data)
	if err != nil || status >= 300 {
		printInfo("错误", fmt.Sprintf("创建远程仓库失败 (%d): %s", status, string(body)))
		return
	}

	var result RepoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		printInfo("错误", fmt.Sprintf("解析远程仓库响应失败: %v", err))
		return
	}

	printSuccess("远程仓库创建成功", result.FullName)
	printInfo("仓库地址",
		fmt.Sprintf("SSH : %s", result.SSHURL),
		fmt.Sprintf("HTTP: %s", result.CloneURL),
		fmt.Sprintf("WEB : %s", result.HTMLURL),
	)
	printNextStep("可在现有本地仓执行: git remote add origin " + result.CloneURL)
}

// DeleteLocalBare 删除本地裸仓。
func DeleteLocalBare(args []string, cfg *config.Config) {
	if len(args) < 1 {
		printInfo("用法", "rm -lc <仓库名>")
		return
	}
	name := args[0]
	localPath := filepath.Join(cfg.LocalRepoPath, name+".git")

	if !dirExists(localPath) {
		printInfo("提示", "本地裸仓不存在: "+localPath)
		return
	}

	if err := os.RemoveAll(localPath); err != nil {
		printInfo("错误", fmt.Sprintf("删除失败: %v", err))
		return
	}
	printSuccess("已删除本地裸仓", localPath)
}

// ListLocalBare 列出本地裸仓。
func ListLocalBare(cfg *config.Config) {
	files, err := os.ReadDir(cfg.LocalRepoPath)
	if err != nil {
		printInfo("错误", fmt.Sprintf("读取本地仓目录失败: %v", err))
		return
	}
	printInfo("本地裸仓列表")
	for _, f := range files {
		if f.IsDir() && strings.HasSuffix(f.Name(), ".git") {
			repoName := strings.TrimSuffix(f.Name(), ".git")
			clonePath := filepath.Join(cfg.LocalRepoPath, f.Name())
			fmt.Printf("   - %s\n     CLONE: %s\n", repoName, clonePath)
		}
	}
	fmt.Println()
}

// DeleteRepo 删除 Forgejo 远程仓。
func DeleteRepo(cfg *config.Config, args []string) {
	if len(args) < 1 {
		printInfo("用法", "rm -rt <仓库名>")
		return
	}
	name := args[0]
	user := getUser(cfg)
	if user == "" {
		return
	}

	url := fmt.Sprintf("%s/api/v1/repos/%s/%s", cfg.ForgejoURL, user, name)
	_, status, err := doRequest("DELETE", url, cfg.Token, nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status >= 200 && status < 300 {
		printSuccess("删除远程仓成功")
	} else {
		printInfo("错误", fmt.Sprintf("删除远程仓失败 (%d)", status))
	}
}

// ListRepos 列出 Forgejo 远程仓。
func ListRepos(cfg *config.Config) {
	user := getUser(cfg)
	if user == "" {
		return
	}
	url := fmt.Sprintf("%s/api/v1/users/%s/repos", cfg.ForgejoURL, user)
	body, status, err := doRequest("GET", url, cfg.Token, nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status >= 200 && status < 300 {
		var repos []RepoResponse
		if err := json.Unmarshal(body, &repos); err != nil {
			printInfo("错误", fmt.Sprintf("解析仓库列表失败: %v", err))
			return
		}
		printInfo("远程仓列表")
		for _, r := range repos {
			fmt.Printf("   - %s\n     SSH : %s\n     HTTP: %s\n", r.FullName, r.SSHURL, r.CloneURL)
		}
		fmt.Println()
	} else {
		printInfo("错误", fmt.Sprintf("获取失败 (%d)", status))
	}
}

func ensureReadmeFile(name, desc string) error {
	if _, err := os.Stat("README.md"); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	readmeContent := fmt.Sprintf("# %s\n", name)
	if desc != "" {
		readmeContent += fmt.Sprintf("\n%s\n", desc)
	}
	if runtime.GOOS == "windows" {
		readmeContent = strings.ReplaceAll(readmeContent, "\n", "\r\n")
	}
	return os.WriteFile("README.md", []byte(readmeContent), 0644)
}

func ensureGitignoreFile() error {
	if _, err := os.Stat(".gitignore"); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	content := strings.Join([]string{
		"# OS files",
		".DS_Store",
		"Thumbs.db",
		"",
		"# Editor files",
		".vscode/",
		".idea/",
		"",
		"# Logs and local env",
		"*.log",
		".env",
		".env.*",
		"",
		"# Build output",
		"dist/",
		"build/",
		"out/",
		"",
	}, "\n")
	if runtime.GOOS == "windows" {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}
	return os.WriteFile(".gitignore", []byte(content), 0644)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
