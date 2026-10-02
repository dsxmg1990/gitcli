package main

import (
	"fmt"
	"os"

	"gitcli/config"
	gitea "gitcli/git"
)

func showHelp() {
	fmt.Print(`
GiteaCLI 工具

用法:
  giteacli <命令> [参数]

命令:
  conf -add lc <name> <path>             添加本地裸仓 Profile
  conf -add fg <name> <url>              添加 Forgejo Profile（隐藏输入 token）
  conf -add gh <name> [api-url]          添加 GitHub Profile（默认 api.github.com）
  conf -df <name>                        设为默认 Profile
  conf -set <name>                       修改 Profile 地址或 token
  conf -ls                               列出 Profile
  conf -rm <name>                        删除 Profile
  init <name> <desc> [private]           初始化项目、创建 README/.gitignore 并关联默认仓
  new  <name> <desc> [private]           仅创建默认仓
  rm   <name>                            删除默认仓
  ls                                     列出默认仓

说明:
  [private] 不填写时，默认使用 config.yaml 中的 default_private。
  init/new/rm/ls 根据默认 Profile 自动使用本地、Forgejo 或 GitHub。
`)
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("错误:", err)
		return
	}

	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" || os.Args[1] == "help" {
		showHelp()
		return
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "conf", "config":
		if err := config.HandleCommand(cfg, args); err != nil {
			fmt.Println("错误:", err)
		}
	case "init":
		if len(args) < 2 {
			showHelp()
			return
		}
		activeCfg, provider, ok := activeProfile(cfg)
		if !ok {
			return
		}
		switch provider {
		case "local":
			gitea.InitLocalRepo(args, activeCfg)
		case "github":
			gitea.InitGitHubRemoteRepo(args, activeCfg)
		default:
			gitea.InitRemoteRepo(args, activeCfg)
		}
	case "new":
		if len(args) < 2 {
			showHelp()
			return
		}
		activeCfg, provider, ok := activeProfile(cfg)
		if !ok {
			return
		}
		switch provider {
		case "local":
			gitea.CreateLocalBare(args, activeCfg)
		case "github":
			gitea.CreateGitHubRemoteOnly(args, activeCfg)
		default:
			gitea.CreateRemoteOnly(args, activeCfg)
		}
	case "rm":
		if len(args) < 1 {
			showHelp()
			return
		}
		activeCfg, provider, ok := activeProfile(cfg)
		if !ok {
			return
		}
		switch provider {
		case "local":
			gitea.DeleteLocalBare(args, activeCfg)
		case "github":
			gitea.DeleteGitHubRepo(activeCfg, args)
		default:
			gitea.DeleteRepo(activeCfg, args)
		}
	case "ls":
		if len(args) != 0 {
			showHelp()
			return
		}
		activeCfg, provider, ok := activeProfile(cfg)
		if !ok {
			return
		}
		switch provider {
		case "local":
			gitea.ListLocalBare(activeCfg)
		case "github":
			gitea.ListGitHubRepos(activeCfg)
		default:
			gitea.ListRepos(activeCfg)
		}
	default:
		fmt.Println("未知命令:", cmd)
		showHelp()
	}
}

func activeProfile(cfg *config.Config) (*config.Config, string, bool) {
	activeCfg, provider, err := cfg.ActiveProfileConfig()
	if err != nil {
		fmt.Println("错误:", err)
		return nil, "", false
	}
	return activeCfg, provider, true
}
