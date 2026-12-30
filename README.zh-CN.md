# WireReq

[English](README.md)

WireReq 是一个用 Go 编写、基于 [MyGo](https://github.com/egoist/mygo) 原生界面的桌面 API 客户端，面向 HTTP、GraphQL、gRPC 和 WebSocket 调试。目标是启动快、界面直接，并让请求数据留在本机。

> **当前状态：v0.8.2 已发布。** HTTP、GraphQL、WebSocket 和 OpenAPI / Postman 导入已经端到端可用，并支持环境变量、鉴权、保存的响应变体、历史记录、快捷键和界面无障碍标签。响应支持原始流式展示、按类型自动格式化与图片自动预览，并提供 Hex 回退。自动更新使用 MyGo 官方签名更新器，在应用目录内替换文件并自动重启，同时保留现有中文更新界面。v0.6.0 新增面向 AI agent 的 headless CLI，并将界面文案迁移到 MyGo catalog；v0.6.1 修复更新完成后未自动重启应用的问题；v0.6.2 内嵌 agent 说明并新增 `help` 子命令与「Agent 集成」设置页，统一设置导航图标；v0.6.3 为 URL 变量增加三态着色与实际地址预览（secret 打码、一键复制），并优化新建菜单图标；v0.7.0 新增 GraphQL 请求支持（独立入口与 Body 切换、Query/Variables/Operation Name、Postman/cURL/OpenAPI 导入导出与 CLI `send`）；v0.7.1 为 GraphQL 请求增加 `GQL` 侧栏徽章与可拖动的 Query/Variables 分栏，强化请求/响应分界并优化分割线拖动流畅度；v0.8.0 新增 gRPC 工作区与 CLI 支持（反射 / 本地 `.proto`、独立反射地址、一元调用、Metadata 与 TLS 下拉）；v0.8.1 新增 gRPC 服务器流 / 客户端流 / 双向流，客户端流与双向流采用逐条发送的会话式交互与收发时间线，并重做协议选择器的锁图标与配色；v0.8.2 重做更新弹窗并使用 MyGo 原生 Markdown 渲染版本说明，自动保存改为防抖异步写入并优化启动读取，修复切换英文界面不立即生效的问题，并精简内部结构。Windows、macOS 和 Linux 安装包通过 [GitHub Releases](https://github.com/liwook/WireReq/releases) 发布。

## 启动速度速览

三款导入同一份集合后交错实测：

| 应用 | 版本 | 架构 | `T_window` P50 | `T_full` P50 / P95 | `wait` P50 |
| --- | --- | --- | --- | --- | --- |
| **WireReq** | 0.5.5 | Go + MyGo（Native UI，无 WebView2） | **145.6 ms** | ![403.4 / 442.1 ms](https://img.shields.io/badge/403.4%20%2F%20442.1%20ms-2da44e?style=flat-square) | **257.9 ms** |
| Yaak | 2026.9.1 | Tauri + Rust + React（WebView2） | 616.0 ms | ![884.8 / 896.3 ms](https://img.shields.io/badge/884.8%20%2F%20896.3%20ms-8c959f?style=flat-square) | 268.9 ms |
| ApiArk | 0.4.6 | Tauri v2（WebView2） | 44.2 ms | ![859.5 / 871.4 ms](https://img.shields.io/badge/859.5%20%2F%20871.4%20ms-8c959f?style=flat-square) | 815.5 ms |

指标含义：`T_window` = 启动到出现可见主窗口；`T_full`（主指标）= 启动到主界面完整显示（含白屏）；`wait = T_full − T_window` = 窗口弹出后的等待（含白屏与判定滞后）。P50 / P95 为 10 次测量的中位数 / 第 95 百分位（10 次样本下 P95 即最大值）。

测试环境：Windows 11 专业版 26H2 / AMD Ryzen 5 5600 / 16 GB RAM / WebView2 151.0.4129.59，2560×1440（含虚拟显示驱动）。

ApiArk 窗口弹出最快但白屏约 781 ms；`T_full` 口径下 WireReq 快约 2.1 倍，且无白屏——其 `wait` 257.9 ms 是窗口出现后到界面完全稳定并通过参考比对的等待（含 30 fps 帧量化 ≤33 ms，以及 3 帧稳定/前台校验失败时的重置滞后）。对照组（WebView2 热运行时）差异 <1%。判定方法、已知限制与复现命令见 [启动速度测试详情](docs/benchmark.md)。

## 界面预览


| HTTP 请求                                            | 鉴权                                          |
| ---------------------------------------------------- | --------------------------------------------- |
| ![WireReq HTTP 工作区](docs/screenshots/m2-http.png) | ![Bearer Token 鉴权](docs/screenshots/m2-auth.png) |


| 环境管理                                         | 请求历史                                             |
| ------------------------------------------------ | ---------------------------------------------------- |
| ![WireReq 环境管理](docs/screenshots/m2-env.png) | ![WireReq 历史记录](docs/screenshots/m2-history.png) |

WebSocket 工作区：

![WireReq WebSocket 工作区](docs/screenshots/m3-ws.png)

OpenAPI 导入对话框：

![WireReq OpenAPI 导入](docs/screenshots/m4-import.png)

## 当前已实现

- **HTTP：** 常用方法、路径和查询参数、请求头、JSON/文本/表单/multipart/二进制请求体、Bearer/Basic/API Key 鉴权、取消、重定向、Cookie、chunked/SSE 原始流式展示和响应查看。
- **GraphQL：** 新建菜单中的独立 GraphQL 入口，或把已有 HTTP 请求的 Body 切换为 GraphQL；独立的 Query、Variables（JSON）、Operation Name 编辑区，复用 HTTP 鉴权、环境变量插值、响应查看、历史与 CLI `send`；支持 Postman Collection 的 `graphql` 请求体导入导出、cURL 与 OpenAPI 导出。
- **gRPC：** 独立 gRPC 工作区，支持服务端反射（v1 / v1alpha 自动回退）与本地 `.proto` 文件两种 Proto 来源、方法发现与选择、一元与流式（服务器流 / 客户端流 / 双向流）调用、请求消息 JSON、客户端流与双向流的会话式逐条发送（含「发送后清空输入」与收发时间线）、Metadata、TLS / 跳过证书校验 / CA 证书、实时流式响应与状态码、Header/Trailer 展示；环境变量插值与 CLI `send` 同样支持，CLI 另提供 `--proto`、`--proto-path`、`--reflection`、`--plaintext`。
- **响应：** 状态栏、响应头、带语法高亮的文本响应体、原始流式展示、保存的响应变体、响应正文的复制与保存文件、10 MiB 响应上限和截断提示，以及二进制响应的十六进制预览。
- **响应预览：** JSON 格式化切换、PNG/JPEG/GIF/WebP/BMP/SVG 自动图片预览，以及图片解码失败时的 Hex 回退。
- **WebSocket：** ws/wss 连接、请求头和逗号分隔的子协议、连接/取消/断开、文本/JSON 和通过文件路径发送的二进制消息、每次会话内存中的消息流、关闭码和关闭原因，以及环境变量插值。
- **环境：** 支持 `{{名称}}` 插值的环境变量、保存在操作系统凭据存储中的密钥变量，以及当前环境的持久化；URL 含变量时会在地址栏下方实时显示当前环境解析后的实际地址。
- **OpenAPI 导入：** 从本地文件或 HTTP(S) URL 导入 OpenAPI 3.0/3.1 的 JSON 或 YAML；每个操作生成为一个 HTTP 请求，并带上 servers 前缀 URL、路径/查询/请求头参数和 JSON 请求体示例。
- **Postman 导入：** 从本地文件或 HTTP(S) URL 导入 Postman Collection v2.1 JSON，支持自动识别格式和拖放。会映射文件夹、请求、查询参数、请求头、请求体、鉴权继承、响应示例和集合变量；变量会创建环境，脚本和暂不支持的字段会跳过并给出提示。
- **工作区：** 集合、请求标签页、本地自动保存，以及最近 100 条请求历史；历史 URL 只保留 scheme/host/path，且不保存请求头、请求体、鉴权信息或已解析敏感值。
- **外观设置：** 支持简体中文 / English 界面语言、浅色 / 深色 / 跟随系统主题、背景预设、主色选择、60%–140% 字体大小、紧凑 / 标准密度，以及面板宽度记忆。
- **通用设置：** 支持配置请求超时、自动跟随重定向、无缓存头和关闭窗口确认；默认值保持当前请求行为。
- **更新：** Windows 静默安装完成后，会在安装器和旧进程退出后自动重启；macOS、Linux 和非 `.exe` 安装包会提示手动启动新版本。
- **原生界面：** 支持 Windows、macOS 和 Linux。

当前版本暂不包含：脚本和断言、OAuth2 浏览器授权、`.proto` 导入、Mock Server、云同步和插件系统。

## Headless CLI（供 AI Agent 调用）

带子命令运行时，WireReq 不启动图形界面，直接以单行 JSON 输出，可让外部 AI agent 调用你在桌面端已调通的请求（不涉及任何模型 API 密钥）：

```sh
WireReq.exe list                  # 列出已保存请求
WireReq.exe get <id>              # 查看请求定义（凭据已脱敏）
WireReq.exe schema <id>           # 查看所需环境变量与凭据变量名
WireReq.exe send <id> --env-var TOKEN=...   # 发送 HTTP / GraphQL / gRPC 请求
```

打开软件进入 **设置 → 工具 → Agent 集成**，即可查看本机执行文件路径、一键复制/保存 Agent 规则片段（完整说明已内嵌在程序中，无需安装目录附带文档）。运行 `WireReq.exe help` 也能获取完整说明。

公共选项：`--data-dir <dir>`、`--env <name>`、`--env-var NAME=VALUE`（可重复）、`--timeout 10s`；`send` 支持 HTTP、GraphQL 与 gRPC（WebSocket 请在 GUI 中使用），gRPC 另支持 `--proto <file>`、`--proto-path <dir>`、`--reflection`、`--plaintext`。不读取系统凭据库；secret 只认显式 `--env-var`。输出为单行 UTF-8 JSON；在 Windows PowerShell 5.1 中需先执行 `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)` 再重定向 stdout（如 `.\WireReq.exe list | Out-String`），否则中文乱码；PowerShell 7 / macOS / Linux 无需设置。详见 [docs/agent-cli.md](docs/agent-cli.md)。

## 开发

环境要求：

- Go 1.27.5 或更高版本。模块中声明了所需工具链，在 `GOTOOLCHAIN=auto`（默认）时 Go 会自动下载。
- 不需要 Node.js 或 Bun，这是原生界面项目。

MyGo CLI 已经通过 `go.mod` 的 tool 依赖固定版本，直接用 `go tool mygo` 调用即可，不需要全局安装 `mygo`。

```sh
go tool mygo dev        # 启动带实时重载的开发版本
go test ./... -cover    # 无窗口 UI 测试、单元测试和覆盖率
go tool mygo vet .      # Go 与 MyGo 原生界面检查
go tool mygo build      # 打包本平台的程序
```

CI 会在 Linux、macOS 和 Windows 上执行格式检查、带覆盖率汇总的测试、`go vet`、MyGo vet 和构建。

发布版本时，确保 `mygo.json` 中的版本号与标签一致，然后推送 `v*` 标签，GitHub Actions 会打包 Windows、macOS 和 Linux 产物并创建 GitHub Release：

```sh
git tag vX.Y.Z
git push origin main
git push origin vX.Y.Z
```

## 快捷键

Windows 和 Linux 使用 `Ctrl`，macOS 使用 `Cmd`：

| 快捷键                     | 作用                                                            |
| -------------------------- | --------------------------------------------------------------- |
| `Ctrl/Cmd+N`               | 新建请求                                                        |
| `Ctrl/Cmd+Enter`           | 发送当前 HTTP / GraphQL 请求；调用 gRPC；WebSocket 已连接时发送消息 |
| `Ctrl/Cmd+.` 或 `Esc`      | 取消正在发送的 HTTP / gRPC 请求或正在连接的 WebSocket            |
| `Ctrl/Cmd+1` / `Ctrl/Cmd+2` | 切换到集合 / 历史侧栏                                          |
| `Ctrl/Cmd+3`               | 打开环境管理                                                    |
| `Ctrl/Cmd+I`               | 打开导入对话框                                                  |

## 日志

WireReq 会把警告和错误写入 `<用户数据目录>/wirereq.log`，与 `workspace.json` 位于同一目录。日志文件超过 1 MB 时轮转，最多保留 3 个备份和 14 天。日志不会记录请求体、响应体、Header 值、Token、API Key、密钥值或完整 URL。如果文件日志初始化失败，WireReq 会退回输出到 stderr。

## 贡献

欢迎提交小修复和文档改进；较大的改动请先开 issue 讨论。

## 许可证

[MIT](LICENSE)
