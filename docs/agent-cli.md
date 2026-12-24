# 用 AI Agent 调用 WireReq 已保存的请求

WireReq 带子命令运行时是 headless CLI，不启动桌面窗口，也不需要任何模型 API 密钥。它让外部 AI agent（Cursor、Claude Code 等）发现并调用你在 WireReq GUI 里调通的请求。

## agent 如何找到执行文件

agent 不会自动发现程序。任选其一：

1. **项目规则中写绝对路径（推荐，不改安装）**：把下面片段加入你的 agent 项目规则（例如 `.cursor/rules/*.mdc`、`CLAUDE.md` 或 `.codebuddy` 规则），把路径换成你本机安装位置（Windows 默认 `%LOCALAPPDATA%\Programs\WireReq\WireReq.exe`）：

   ```text
   WireReq CLI: "C:\Users\<you>\AppData\Local\Programs\WireReq\WireReq.exe"
   无参启动 GUI；带子命令以单行 JSON 输出，不需要图形界面。
   可用子命令：list、get <id>、schema <id>、send <id>。
   公共选项：--data-dir <dir>、--env <name>、--env-var NAME=VALUE（可重复）、--timeout 10s。
   ```

2. **加入 PATH（跨项目通用）**：把 WireReq 安装目录（Windows 默认 `%LOCALAPPDATA%\Programs\WireReq`）加入用户 PATH，或在该目录中放一个 `wirereq` shim；新开终端后，任何 agent 都可以直接用 `wirereq` 调用。

## 典型调用流程

```sh
# 1. 发现已保存的请求
wirereq list

# 2. 查看请求定义（凭据字段已脱敏，仅保留 {{变量}} 模板与 secretRef）
wirereq get <id>

# 3. 查看该请求需要的环境变量与凭据变量名
wirereq schema <id>

# 4. 执行；所有密钥都由调用方显式传入，不读取系统凭据库
wirereq send <id> --env-var TOKEN=... --env-var WIREREQ_AUTH_TOKEN=...
```

所有结果（含错误）都是单行 JSON，带 `ok` 字段。在 PowerShell 中执行 GUI 子系统程序时 `$LASTEXITCODE` 可能为空，因此请始终解析 `ok` 而不是只依赖退出码；在 Bash / Python 中失败会返回非零退出码。

## 凭据约定

- 环境变量中的 secret 变量不会从磁盘读取，必须通过 `--env-var NAME=VALUE` 显式提供，且不会出现在 `get` / `schema` / `send` 的输出中。
- 请求鉴权字段若保存在系统凭据库中（`secretRef` 非空），CLI 用固定的三个变量名接收显式注入：
  - Bearer Token：`WIREREQ_AUTH_TOKEN`
  - Basic 密码：`WIREREQ_AUTH_PASSWORD`
  - API Key 值：`WIREREQ_AUTH_APIKEY`
- 不要将真实密钥写入 `workspace.json`、prompt 或日志；由用户按需注入。
