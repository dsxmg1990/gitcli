# gitcli

`gitcli` 是一个面向个人日常使用的 Git 懒人工具，主要帮你快速处理三类事情：

- 本地裸仓库
- Forgejo 远程仓库
- GitHub 远程仓库

支持的操作：

- `init` 初始化当前目录并关联仓库
- `new` 仅创建仓库
- `rm` 删除仓库
- `ls` 列出仓库

## 命令用法

### 本地裸仓

```bash
gitcli init -lc <name>
gitcli new  -lc <name>
gitcli rm   -lc <name>
gitcli ls   -lc
```

### Forgejo 远程仓

```bash
gitcli init -rt <name> <desc> [private]
gitcli new  -rt <name> <desc> [private]
gitcli rm   -rt <name>
gitcli ls   -rt
```

### GitHub 远程仓

GitHub 远程仓使用 `-gh` 标识：

```bash
gitcli init -rt -gh <name> <desc> [private]
gitcli new  -rt -gh <name> <desc> [private]
gitcli rm   -rt -gh <name>
gitcli ls   -rt -gh
```

## README 初始化行为

执行任意 `init` 命令（`init -lc`、`init -rt` 或 `init -rt -gh`）时：

- 如果当前目录已经存在 `README.md`，程序会保留现有文件，不会覆盖
- 如果当前目录不存在 `README.md`，程序才会自动创建一个默认 README；本地仓只写入仓库名，远程仓还会写入描述
- 如果当前目录已经存在 `.gitignore`，程序会保留现有文件，不会覆盖
- 如果当前目录不存在 `.gitignore`，程序才会自动创建默认忽略规则

这次已经把原来“每次初始化都覆盖 README.md”的逻辑改掉了。

## private 默认值

`[private]` 用来控制创建远程仓库时，仓库是公开还是私有。

这个参数只影响 Forgejo / GitHub 远程仓库，也就是：

```bash
gitcli init -rt <name> <desc> [private]
gitcli init -rt -gh <name> <desc> [private]
gitcli new  -rt <name> <desc> [private]
gitcli new  -rt -gh <name> <desc> [private]
```

本地裸仓命令 `-lc` 不使用这个参数。

`[private]` 可以不填写。

如果不填写，程序会读取 `config.yaml` 中的：

```yaml
default_private: false
```

例如：

```bash
gitcli new -rt -gh myrepo "我的 GitHub 仓库"
```

如果 `default_private: false`，就创建公开仓库。  
如果 `default_private: true`，就创建私有仓库。

也可以在命令最后显式传入 `true`，临时创建私有仓库：

```bash
gitcli new -rt -gh myrepo "我的 GitHub 仓库" true
```

## 配置文件

程序会从可执行文件所在目录读取 `config.yaml`。

唯一支持的配置格式：

```yaml
forgejo_url: http://192.168.2.168:3000
token: your_forgejo_token
github_api_url: https://api.github.com
github_token: your_github_token
default_private: false
local_repo_path: D:/gitea_repos
```

### 配置项说明

- `forgejo_url`: Forgejo 服务地址
- `token`: Forgejo token
- `github_api_url`: GitHub API 地址，通常固定为 `https://api.github.com`
- `github_token`: GitHub token
- `default_private`: 不填写 `[private]` 时的默认值
- `local_repo_path`: 本地裸仓库存放目录

## 跨平台路径说明

`local_repo_path` 需要按系统填写。

### Windows

```yaml
local_repo_path: D:/gitea_repos
```

或：

```yaml
local_repo_path: C:/Users/yourname/gitea_repos
```

### Linux

```yaml
local_repo_path: /home/yourname/gitea_repos
```

### macOS

```yaml
local_repo_path: /Users/yourname/gitea_repos
```

如果你不填写 `local_repo_path`，程序会自动给一个默认目录：

- Windows: `~/gitea_repos`
- Linux: `~/gitea_repos`
- macOS: `~/gitea_repos`

## 注意

- GitHub API 地址要写 `https://api.github.com`，不要写 `https://github.com`
- GitHub 命令要写 `-gh`，例如 `gitcli ls -rt -gh`
- 当前程序只识别 `-gh`，不识别 `gh`
- 不要把真实 token 提交到仓库里
