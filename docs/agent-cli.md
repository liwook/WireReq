# 用 AI Agent 调用 WireReq 已保存的请求

WireReq 带子命令运行时是 headless CLI，不启动桌面窗口，也不需要任何模型 API 密钥。它让外部 AI agent（Cursor、Claude Code 等）发现并调用你在 WireReq GUI 里调通的请求。

## 最快上手：软件内一键配置

打开 WireReq，进入 **设置 → 工具 → Agent 集成**：

- 显示当前 `WireReq.exe` 的完整路径，可一键复制；
- 一键复制或保存已填好本机路径的 Agent 规则片段（`wirereq-agent.md`），粘到 `CLAUDE.md`、`.cursor/rules/*.mdc` 或 `.codebuddy` 规则即可；
- 本说明已内嵌在可执行文件中，安装包不需要附带文档文件，通过 `WireReq.exe help` 也可查看。

命令行同样可以自述用法：`WireReq.exe help` 返回单行 JSON，包含本机路径、规则片段、命令速查和完整说明，方便 agent 自行发现（PowerShell 5.1 需先设置 UTF-8 输出编码，见下文）。

## agent 如何找到执行文件

agent 不会自动发现程序。任选其一：

1. **项目规则中写绝对路径（推荐，不改安装）**：直接点击软件「Agent 集成」页的「复制规则」即可获得填好本机路径的片段；或把下面模板加入你的 agent 项目规则（例如 `.cursor/rules/*.mdc`、`CLAUDE.md` 或 `.codebuddy` 规则），把路径换成你本机安装位置（Windows 默认 `%LOCALAPPDATA%\Programs\WireReq\WireReq.exe`）：

   ```text
   WireReq CLI: "C:\Users\<you>\AppData\Local\Programs\WireReq\WireReq.exe"
   无参启动 GUI；带子命令以单行 JSON 输出，不需要图形界面。
   可用子命令：list、get <id>、schema <id>、send <id>、help。
   公共选项：--data-dir <dir>、--env <name>、--env-var NAME=VALUE（可重复）、--timeout 10s。
   PowerShell 5.1 需先执行 [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
   并重定向 stdout（如 .\WireReq.exe list | Out-String），否则中文乱码；
   PowerShell 7 / Bash / macOS / Linux 无需额外设置。
   ```

2. **加入 PATH（跨项目通用）**：把 WireReq 安装目录（Windows 默认 `%LOCALAPPDATA%\Programs\WireReq`）加入用户 PATH；新开终端后，任何 agent 都可以直接用 `WireReq.exe` 调用。

## 典型调用流程

```sh
# 1. 发现已保存的请求
WireReq.exe list

# 2. 查看请求定义（凭据字段已脱敏，仅保留 {{变量}} 模板与 secretRef）
WireReq.exe get <id>

# 3. 查看该请求需要的环境变量与凭据变量名
WireReq.exe schema <id>

# 4. 执行；所有密钥都由调用方显式传入，不读取系统凭据库
WireReq.exe send <id> --env-var TOKEN=... --env-var WIREREQ_AUTH_TOKEN=...
```

所有结果（含错误）都是单行 UTF-8 JSON，带 `ok` 字段；失败时返回非零退出码。建议始终解析 `ok` 判断成败。

`send` 支持 HTTP、GraphQL 与 gRPC 请求；WebSocket 请求请在 GUI 中使用。gRPC 默认使用请求中保存的 Proto 来源（服务端反射或本地 `.proto` 文件），命令行可用 `--proto <file>`（可重复）、`--proto-path <dir>`（可重复）、`--reflection`、`--plaintext` 覆盖；鉴权字段会映射为 gRPC metadata。

## 在 PowerShell 中使用

`WireReq.exe` 是 Windows GUI 子系统程序（无参双击时不弹控制台窗口），PowerShell 不会把控制台 stdout 交给它，因此**直接裸跑 `.\WireReq.exe list` 看不到输出**。需要显式重定向 stdout；另外 Windows PowerShell 5.1 默认按系统 ANSI 代码页（GBK）解码外部程序输出，要先切到 UTF-8 才能正确显示中文：

```powershell
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

# 方式一：管道（适合快速查看）
.\WireReq.exe list | Out-String

# 方式二：Start-Process（同时拿到退出码，适合脚本与 agent）
$p = Start-Process -FilePath .\WireReq.exe -ArgumentList "send", "req-1", "--env-var", "TOKEN=..." `
  -RedirectStandardOutput "$env:TEMP\wirereq-out.json" -NoNewWindow -Wait -PassThru
Get-Content "$env:TEMP\wirereq-out.json" -Encoding UTF8
$p.ExitCode
```

这行设置也可以放进 `$PROFILE` 一次配置永久生效；PowerShell 7 默认就是 UTF-8，无需设置。Bash、Python `subprocess`、以及 MCP stdio 等通过管道捕获 stdout 的调用方在 macOS / Linux 上也无需额外处理，直接运行即可。

## 凭据约定

- 环境变量中的 secret 变量不会从磁盘读取，必须通过 `--env-var NAME=VALUE` 显式提供，且不会出现在 `get` / `schema` / `send` 的输出中。
- 请求鉴权字段若保存在系统凭据库中（`secretRef` 非空），CLI 用固定的三个变量名接收显式注入：
  - Bearer Token：`WIREREQ_AUTH_TOKEN`
  - Basic 密码：`WIREREQ_AUTH_PASSWORD`
  - API Key 值：`WIREREQ_AUTH_APIKEY`
- 不要将真实密钥写入 `workspace.json`、prompt 或日志；由用户按需注入。
