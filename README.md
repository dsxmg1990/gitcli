# GiteaCLI

`gitcli` 是一个用于管理本地裸仓、Forgejo 和 GitHub 仓库的命令行工具。先配置一个默认 Profile，之后用同一组仓库命令即可操作对应平台。

## 快速开始

先添加一个 Profile。首次添加的 Profile 会自动成为默认项；之后可用 `conf -df` 切换。

```powershell
# 本地裸仓
gitcli conf -add lc home G:\git-servers

# Forgejo（随后隐藏输入 token）
gitcli conf -add fg nasfg http://192.168.2.168:3000

# GitHub 官方站（随后隐藏输入 token）
gitcli conf -add gh github

# 切换默认 Profile
gitcli conf -df home
```

然后直接创建或管理仓库：

```powershell
gitcli init project "项目说明"
gitcli new another-project "项目说明"
gitcli ls
gitcli rm another-project
```

## 命令总览

```text
gitcli conf -add lc <name> <path>
gitcli conf -add fg <name> <url>
gitcli conf -add gh <name> [api-url]
gitcli conf -df <name>
gitcli conf -set <name>
gitcli conf -ls
gitcli conf -rm <name>

gitcli init <name> <desc> [private]
gitcli new  <name> <desc> [private]
gitcli rm   <name>
gitcli ls
```

`conf` 的子命令必须使用连字符，例如 `conf -ls`；`conf ls` 无效。

## Profile 管理

Profile 决定 `init`、`new`、`rm` 和 `ls` 操作哪个平台。执行 `conf -ls` 可以查看当前所有 Profile 和默认项。

### 本地裸仓

```powershell
gitcli conf -add lc home G:\git-servers
```

`lc` 表示本地裸仓目录。将其设为默认 Profile 后：

- `init project "说明"`：创建 `G:\git-servers\project.git`，初始化当前目录为 Git 仓库并添加 `origin`。
- `new project "说明"`：只创建 `G:\git-servers\project.git`。
- `ls`：列出 `G:\git-servers` 下的裸仓。
- `rm project`：删除 `G:\git-servers\project.git`，不会删除当前项目目录。

### Forgejo

```powershell
gitcli conf -add fg nasfg http://192.168.2.168:3000
```

`fg` 表示 Forgejo。命令会要求隐藏输入 token；URL 应为 Forgejo 服务根地址。

### GitHub 与 GitHub Enterprise

```powershell
# GitHub 官方 API，默认 https://api.github.com
gitcli conf -add gh github

# GitHub Enterprise API
gitcli conf -add gh github-work https://github.company.internal/api/v3
```

`gh` 表示 GitHub。GitHub Enterprise 必须填写 API 地址，不是普通 Web 地址。

### 切换、修改与删除

```powershell
gitcli conf -df nasfg       # 设为默认 Profile
gitcli conf -set nasfg      # 修改地址或 token
gitcli conf -ls             # 列出 Profile
gitcli conf -rm github-work # 删除 Profile
```

删除默认 Profile 后不会自动选择新的默认项，请再执行 `conf -df <name>`。

## 仓库操作

仓库操作始终使用当前默认 Profile，因此不再需要 `-lc`、`-rt` 或 `-gh` 参数。

### `init <name> <desc> [private]`

初始化当前目录并关联默认仓库。

- 本地 Profile：创建本地裸仓，执行 `git init`，并添加 `origin`。
- Forgejo / GitHub Profile：创建远程仓，执行 `git init`，并添加远程 `origin`。
- 当前目录已有 Git 仓库时，初始化会停止，避免覆盖已有仓库配置。
- 当前目录缺少 `README.md` 或 `.gitignore` 时会自动创建；已有文件不会覆盖。

### `new <name> <desc> [private]`

只创建默认 Profile 中的仓库，不初始化当前目录，也不添加 `origin`。

本地 Profile 中 `<desc>` 不参与本地裸仓创建，但为保持各平台命令一致仍需提供。

### `ls`

列出默认 Profile 下全部仓库。

### `rm <name>`

只删除指定名称的仓库，不会删除全部仓库：

- 本地 Profile：删除 `<path>/<name>.git` 裸仓。
- Forgejo / GitHub Profile：删除当前默认账号下的同名远程仓库。

远程仓删除通常不可恢复，执行前请确认默认 Profile 和仓库名称。

## 私有仓默认值

`[private]` 仅对 Forgejo / GitHub 生效：

```powershell
gitcli init project "项目说明" true
gitcli new project "项目说明" false
```

- 不传该参数时，使用 `config.yaml` 中的 `default_private`。
- `true` 创建私有仓；`false` 创建公开仓。

## 配置文件

程序从可执行文件所在目录读取 `config.yaml`，通常由 `conf` 命令维护。示例：

```yaml
default_profile: home
default_private: false
local_repo_path: G:/git-servers
profiles:
  home:
    provider: local
    url: G:/git-servers
    token: ""
  nasfg:
    provider: forgejo
    url: http://192.168.2.168:3000
    token: your_forgejo_token
  github:
    provider: github
    url: https://api.github.com
    token: your_github_token
```

- `provider` 可为 `local`、`forgejo` 或 `github`。
- 本地 Profile 的 `url` 是裸仓目录；远程 Profile 的 `url` 是 API 或服务地址。
- 远程 token 会写入配置文件；命令输入时不会回显，也不会出现在命令历史中。
- 不要提交包含真实 token 的 `config.yaml`。

## 构建

在 Windows PowerShell 中执行：

```powershell
.\build.ps1
```

脚本生成以下版本：

- `gitcli.exe`：Windows amd64
- `gitcli-linux-amd64`：Linux amd64
- `gitcli-darwin-amd64`：macOS Intel
- `gitcli-darwin-arm64`：macOS Apple Silicon
