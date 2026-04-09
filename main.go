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
  init -lc <name>                        初始化本地仓库并关联本地裸仓
  init -rt <name> <desc> [private]       初始化本地仓库并关联 Forgejo 远程仓
  init -rt -gh <name> <desc> [private]   初始化本地仓库并关联 GitHub 远程仓
  new  -lc <name>                        仅创建本地裸仓
  new  -rt <name> <desc> [private]       仅创建 Forgejo 远程仓
  new  -rt -gh <name> <desc> [private]   仅创建 GitHub 远程仓
  rm   -lc <name>                        删除本地裸仓
  rm   -rt <name>                        删除 Forgejo 远程仓
  rm   -rt -gh <name>                    删除 GitHub 远程仓
  ls   -lc                               列出本地裸仓
  ls   -rt                               列出 Forgejo 远程仓
  ls   -rt -gh                           列出 GitHub 远程仓

说明:
  [private] 不填写时，默认使用 config.yaml 中的 default_private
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
	case "init":
		if len(args) < 1 {
			showHelp()
			return
		}
		switch args[0] {
		case "-lc":
			gitea.InitLocalRepo(args[1:], cfg)
		case "-rt":
			target, rest := gitea.ParseRemoteTarget(args[1:])
			if target == gitea.RemoteTargetGitHub {
				gitea.InitGitHubRemoteRepo(rest, cfg)
			} else {
				gitea.InitRemoteRepo(rest, cfg)
			}
		default:
			showHelp()
		}
	case "new":
		if len(args) < 1 {
			showHelp()
			return
		}
		switch args[0] {
		case "-lc":
			gitea.CreateLocalBare(args[1:], cfg)
		case "-rt":
			target, rest := gitea.ParseRemoteTarget(args[1:])
			if target == gitea.RemoteTargetGitHub {
				gitea.CreateGitHubRemoteOnly(rest, cfg)
			} else {
				gitea.CreateRemoteOnly(rest, cfg)
			}
		default:
			showHelp()
		}
	case "rm":
		if len(args) < 1 {
			showHelp()
			return
		}
		switch args[0] {
		case "-lc":
			gitea.DeleteLocalBare(args[1:], cfg)
		case "-rt":
			target, rest := gitea.ParseRemoteTarget(args[1:])
			if target == gitea.RemoteTargetGitHub {
				gitea.DeleteGitHubRepo(cfg, rest)
			} else {
				gitea.DeleteRepo(cfg, rest)
			}
		default:
			showHelp()
		}
	case "ls":
		if len(args) < 1 {
			showHelp()
			return
		}
		switch args[0] {
		case "-lc":
			gitea.ListLocalBare(cfg)
		case "-rt":
			target, _ := gitea.ParseRemoteTarget(args[1:])
			if target == gitea.RemoteTargetGitHub {
				gitea.ListGitHubRepos(cfg)
			} else {
				gitea.ListRepos(cfg)
			}
		default:
			showHelp()
		}
	default:
		fmt.Println("未知命令:", cmd)
		showHelp()
	}
}
