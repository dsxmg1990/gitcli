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

// ===== ===== =====
// ===== 数据结构 =====
// ===== 远程仓请求/响应结构 =====

// RepoRequest 用于创建远程仓的请求参数
type RepoRequest struct {
	Name        string `json:"name"`        // 仓库名
	Description string `json:"description"` // 仓库描述
	Private     bool   `json:"private"`     // 是否私有
	AutoInit    bool   `json:"auto_init"`   // 是否自动初始化仓库
}

// RepoResponse 创建/查询仓库返回的结构
type RepoResponse struct {
	Name     string `json:"name"`      // 仓库名
	FullName string `json:"full_name"` // 完整仓名：user/repo
	SSHURL   string `json:"ssh_url"`   // SSH 克隆地址
	CloneURL string `json:"clone_url"` // HTTP 克隆地址
	HTMLURL  string `json:"html_url"`  // Web 页面地址
}

// ===== ===== =====
// ===== CLI 输出工具函数 =====

// printSuccess 标记成功信息
func printSuccess(title string, messages ...string) {
	fmt.Printf("✅ %s\n", title)
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

// printInfo 标记信息提示
func printInfo(title string, messages ...string) {
	fmt.Printf("ℹ️ %s\n", title)
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

// printNextStep 提示下一步操作
func printNextStep(messages ...string) {
	fmt.Println("🚀 下一步操作:")
	for _, msg := range messages {
		fmt.Println("   " + msg)
	}
	fmt.Println()
}

// ===== ===== =====
// ===== init -lc：初始化本地仓 + 本地裸仓 =====
func InitLocalRepo(args []string, cfg *config.Config) {
	if len(args) < 1 {
		printInfo("用法", "init -lc <仓库名>")
		return
	}
	name := args[0]
	localPath := filepath.Join(cfg.LocalRepoPath, name+".git")

	// 已存在检查
	if utils.IsGitRepo(".") || dirExists(localPath) {
		printInfo("提示", "当前目录已是 Git 仓库或本地裸仓已存在，停止操作")
		return
	}

	// 创建本地裸仓
	if err := os.MkdirAll(localPath, 0755); err != nil {
		printInfo("错误", fmt.Sprintf("创建目录失败: %v", err))
		return
	}
	if out, err := exec.Command("git", "init", "--bare", localPath).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init --bare 失败: %s %v", string(out), err))
		return
	}
	printSuccess("本地远程仓库已创建", localPath)

	// 初始化当前目录 Git
	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init 失败: %s %v", string(out), err))
		return
	}

	// Windows 下自动处理 LF → CRLF
	if runtime.GOOS == "windows" {
		exec.Command("git", "config", "core.autocrlf", "true").Run()
	}

	// 强制 main 分支
	exec.Command("git", "branch", "-M", "main").CombinedOutput()

	// 添加远程 origin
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

// ===== init -rt：初始化本地仓 + 远程 Gitea 仓 =====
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

	// ---- 新增：远程认证检查 ----
	if err := CheckAuth(cfg); err != nil {
		printInfo("错误", fmt.Sprintf("远程仓库创建失败: %v", err))
		return
	}

	// 已有 Git 仓库检查
	if utils.IsGitRepo(".") {
		printInfo("提示", "当前目录已有 Git 仓库，跳过创建远程仓库")
		return
	}

	// 创建 README.md
	readmeContent := fmt.Sprintf("# %s\n\n%s\n", name, desc)
	if runtime.GOOS == "windows" {
		readmeContent = strings.ReplaceAll(readmeContent, "\n", "\r\n")
	}
	if err := os.WriteFile("README.md", []byte(readmeContent), 0644); err != nil {
		printInfo("错误", fmt.Sprintf("写入 README.md 失败: %v", err))
		return
	}

	// 创建远程仓
	repo := RepoRequest{
		Name:        name,
		Description: desc,
		Private:     private,
		AutoInit:    false,
	}
	data, _ := json.Marshal(repo)
	url := fmt.Sprintf("%s/api/v1/user/repos", cfg.GiteaURL)
	body, status, err := doRequest("POST", url, cfg.Token, data)
	if err != nil || status >= 300 {
		printInfo("错误", fmt.Sprintf("创建远程仓失败 (%d): %s", status, string(body)))
		return
	}
	var result RepoResponse
	json.Unmarshal(body, &result)

	printSuccess("远程仓库创建成功", result.FullName)
	printInfo("仓库地址",
		fmt.Sprintf("SSH : %s", result.SSHURL),
		fmt.Sprintf("HTTP: %s", result.CloneURL),
		fmt.Sprintf("WEB : %s", result.HTMLURL),
	)

	// 初始化本地仓
	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init 失败: %s %v", string(out), err))
		return
	}
	if runtime.GOOS == "windows" {
		exec.Command("git", "config", "core.autocrlf", "true").Run()
	}
	exec.Command("git", "branch", "-M", "main").CombinedOutput()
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

// ===== new -lc：仅创建本地裸仓 =====
func CreateLocalBare(args []string, cfg *config.Config) {
	if len(args) < 1 {
		printInfo("用法", "new -lc <仓库名>")
		return
	}
	name := args[0]
	localPath := filepath.Join(cfg.LocalRepoPath, name+".git")

	// 已存在检查
	if dirExists(localPath) {
		printInfo("提示", "本地裸仓已存在: "+localPath)
		return
	}

	// 创建裸仓
	if err := os.MkdirAll(localPath, 0755); err != nil {
		printInfo("错误", fmt.Sprintf("创建目录失败: %v", err))
		return
	}
	if out, err := exec.Command("git", "init", "--bare", localPath).CombinedOutput(); err != nil {
		printInfo("错误", fmt.Sprintf("git init --bare 失败: %s %v", string(out), err))
		return
	}

	printSuccess("本地裸仓创建成功", localPath)
	printNextStep("手动关联到本地项目: git remote add origin " + localPath)
}

// ===== new -rt：仅创建远程仓 =====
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

	repo := RepoRequest{
		Name:        name,
		Description: desc,
		Private:     private,
		AutoInit:    false,
	}
	data, _ := json.Marshal(repo)
	url := fmt.Sprintf("%s/api/v1/user/repos", cfg.GiteaURL)
	body, status, err := doRequest("POST", url, cfg.Token, data)
	if err != nil || status >= 300 {
		printInfo("错误", fmt.Sprintf("创建远程仓失败 (%d): %s", status, string(body)))
		return
	}
	var result RepoResponse
	json.Unmarshal(body, &result)

	printSuccess("远程仓库创建成功", result.FullName)
	printInfo("仓库地址",
		fmt.Sprintf("SSH : %s", result.SSHURL),
		fmt.Sprintf("HTTP: %s", result.CloneURL),
		fmt.Sprintf("WEB : %s", result.HTMLURL),
	)
	printNextStep("可在现有本地仓执行: git remote add origin " + result.CloneURL)
}

// ===== 删除本地裸仓 =====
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

// ===== ls -lc：列出本地裸仓 =====
func ListLocalBare(cfg *config.Config) {
	files, err := os.ReadDir(cfg.LocalRepoPath)
	if err != nil {
		printInfo("错误", fmt.Sprintf("读取本地仓目录失败: %v", err))
		return
	}
	printInfo("本地裸仓列表")
	for _, f := range files {
		if f.IsDir() && strings.HasSuffix(f.Name(), ".git") {
			fmt.Println("   -", f.Name())
		}
	}
	fmt.Println()
}

// ===== 删除远程仓 =====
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

	url := fmt.Sprintf("%s/api/v1/repos/%s/%s", cfg.GiteaURL, user, name)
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

// ===== ls -rt：列出远程仓 =====
func ListRepos(cfg *config.Config) {
	user := getUser(cfg)
	if user == "" {
		return
	}
	url := fmt.Sprintf("%s/api/v1/users/%s/repos", cfg.GiteaURL, user)
	body, status, err := doRequest("GET", url, cfg.Token, nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("请求失败: %v", err))
		return
	}
	if status >= 200 && status < 300 {
		var repos []RepoResponse
		json.Unmarshal(body, &repos)
		printInfo("远程仓列表")
		for _, r := range repos {
			fmt.Printf("   - %s\n     SSH : %s\n     HTTP: %s\n", r.FullName, r.SSHURL, r.CloneURL)
		}
		fmt.Println()
	} else {
		printInfo("错误", fmt.Sprintf("获取失败 (%d)", status))
	}
}

// ===== ===== =====
// ===== 工具函数 =====
func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
