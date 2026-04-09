package main

import (
	"fmt"
	"os"

	"gitcli/config"
	gitea "gitcli/git"
)

// ===== 显示帮助信息 =====
// 展示 CLI 的使用方式和所有支持的命令
func showHelp() {
	fmt.Print(`
GiteaCLI 工具

用法:
  giteacli <命令> [参数]

命令:
  init -lc <name>                   初始化本地仓库并关联本地裸仓
  init -rt <name> <desc> [private]  初始化本地仓库并关联远程 Gitea
  new  -lc <name>                   仅创建本地裸仓
  new  -rt <name> <desc> [private]  仅创建远程 Gitea 仓
  rm   -lc <name>                   删除本地裸仓
  rm   -rt <name>                   删除远程 Gitea 仓
  ls   -lc                          列出本地裸仓
  ls   -rt                          列出远程 Gitea 仓
`)
}

func main() {

	// ===== 加载配置文件 =====
	// 包含 Gitea 地址、Token、本地仓库存储路径等
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("❌", err)
		return
	}

	// ===== 参数校验 =====
	// 如果没有输入命令 或 输入 help 参数，则显示帮助
	if len(os.Args) < 2 ||
		os.Args[1] == "-h" ||
		os.Args[1] == "--help" ||
		os.Args[1] == "help" {
		showHelp()
		return
	}

	// ===== 解析命令和参数 =====
	cmd := os.Args[1]   // 主命令（init/new/rm/ls）
	args := os.Args[2:] // 子参数

	switch cmd {

	// ================= init =================
	// 初始化仓库（本地 / 远程）
	case "init":
		if len(args) < 1 {
			showHelp()
			return
		}

		switch args[0] {

		// 初始化本地仓 + 本地裸仓
		case "-lc":
			gitea.InitLocalRepo(args[1:], cfg)

		// 初始化本地仓 + 远程 Gitea 仓
		case "-rt":
			gitea.InitRemoteRepo(args[1:], cfg)

		default:
			showHelp()
		}

	// ================= new =================
	// 仅创建仓库（不初始化当前目录）
	case "new":
		if len(args) < 1 {
			showHelp()
			return
		}

		switch args[0] {

		// 创建本地裸仓
		case "-lc":
			gitea.CreateLocalBare(args[1:], cfg)

		// 创建远程 Gitea 仓
		case "-rt":
			gitea.CreateRemoteOnly(args[1:], cfg)

		default:
			showHelp()
		}

	// ================= rm =================
	// 删除仓库（本地 / 远程）
	case "rm":
		if len(args) < 1 {
			showHelp()
			return
		}

		switch args[0] {

		// 删除本地裸仓
		case "-lc":
			gitea.DeleteLocalBare(args[1:], cfg)

		// 删除远程仓
		case "-rt":
			gitea.DeleteRepo(cfg, args[1:])

		default:
			showHelp()
		}

	// ================= ls =================
	// 列出仓库（本地 / 远程）
	case "ls":
		if len(args) < 1 {
			showHelp()
			return
		}

		switch args[0] {

		// 列出本地裸仓
		case "-lc":
			gitea.ListLocalBare(cfg)

		// 列出远程仓
		case "-rt":
			gitea.ListRepos(cfg)

		default:
			showHelp()
		}

	// ===== 未知命令处理 =====
	default:
		fmt.Println("❌ 未知命令:", cmd)
		showHelp()
	}
}
