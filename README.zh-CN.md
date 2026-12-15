# WireReq

[English](README.md)

WireReq 是一个用 Go 编写、基于 [MyGo](https://github.com/egoist/mygo) 原生界面的桌面 API 客户端，面向 HTTP 和 WebSocket 调试。目标是启动快、界面直接，并让请求数据留在本机。

> **当前状态：M4 已完成，并增加 HTTP 响应增强。** HTTP、WebSocket 和 OpenAPI / Postman 导入已经端到端可用，并支持环境变量、鉴权、保存的响应变体和历史记录。HTTP 响应现在支持原始流式展示、JSON 格式化切换和图片自动预览，并提供 Hex 回退。下一个阶段是 M5（打磨与打包），第一个版本计划为 v0.1.0。

## 界面预览


| HTTP 请求                                            | 鉴权                                          |
| ---------------------------------------------------- | --------------------------------------------- |
| ![WireReq HTTP 工作区](docs/screenshots/m2-http.png) | ![API Key 鉴权](docs/screenshots/m2-auth.png) |


| 环境管理                                         | 请求历史                                             |
| ------------------------------------------------ | ---------------------------------------------------- |
| ![WireReq 环境管理](docs/screenshots/m2-env.png) | ![WireReq 历史记录](docs/screenshots/m2-history.png) |

已连接的 WebSocket 工作区：

![WireReq WebSocket 工作区](docs/screenshots/m3-ws.png)

OpenAPI 导入对话框：

![WireReq OpenAPI 导入](docs/screenshots/m4-import.png)

## 当前已实现

- **HTTP：** 常用方法、路径和查询参数、请求头、JSON/文本/表单/multipart/二进制请求体、Bearer/Basic/API Key 鉴权、取消、重定向、Cookie、chunked/SSE 原始流式展示和响应查看。
- **响应：** 状态栏、响应头、带语法高亮的文本响应体、原始流式展示、保存的响应变体、响应正文的复制与保存文件、10 MiB 响应上限和截断提示，以及二进制响应的十六进制预览。
- **响应预览：** JSON 格式化切换、PNG/JPEG/GIF/WebP/BMP/SVG 自动图片预览，以及图片解码失败时的 Hex 回退。
- **WebSocket：** ws/wss 连接、请求头和逗号分隔的子协议、连接/取消/断开、文本/JSON 和通过文件路径发送的二进制消息、每次会话内存中的消息流、关闭码和关闭原因，以及环境变量插值。
- **环境：** 支持 `{{名称}}` 插值的环境变量、保存在操作系统凭据存储中的密钥变量，以及当前环境的持久化。
- **OpenAPI 导入：** 从本地文件或 HTTP(S) URL 导入 OpenAPI 3.0/3.1 的 JSON 或 YAML；每个操作生成为一个 HTTP 请求，并带上 servers 前缀 URL、路径/查询/请求头参数和 JSON 请求体示例。
- **Postman 导入：** 从本地文件或 HTTP(S) URL 导入 Postman Collection v2.1 JSON，支持自动识别格式和拖放。会映射文件夹、请求、查询参数、请求头、请求体、鉴权继承、响应示例和集合变量；变量会创建环境，脚本和暂不支持的字段会跳过并给出提示。
- **工作区：** 集合、请求标签页、本地自动保存，以及最近 100 条请求历史；历史 URL 只保留 scheme/host/path，且不保存请求头、请求体、鉴权信息或已解析敏感值。
- **原生界面：** 支持 Windows、macOS 和 Linux，首版界面语言为中文。

## 下一步

- **M5：** 打磨、快捷键、无障碍、打包，以及首个 v0.1.0 版本。

v0.1 暂不包含：脚本和断言、OAuth2 浏览器授权、GraphQL/gRPC、Mock Server、云同步和插件系统。

## 路线图


| 阶段 | 内容                                     |
| ---- | ---------------------------------------- |
| M0   | 仓库骨架、工具链、CI                     |
| M1   | 使用内存示例数据的原生 UI 布局           |
| M2   | 端到端可用的 HTTP 请求                   |
| M3   | WebSocket 会话                           |
| M4   | API 文档导入（OpenAPI、Postman）         |
| M5   | 打磨、快捷键、无障碍、打包和 v0.1.0 发布 |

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

## 快捷键

Windows 和 Linux 使用 `Ctrl`，macOS 使用 `Cmd`：

| 快捷键                     | 作用                                                            |
| -------------------------- | --------------------------------------------------------------- |
| `Ctrl/Cmd+N`               | 新建请求                                                        |
| `Ctrl/Cmd+Enter`           | 发送当前 HTTP 请求；WebSocket 已连接时发送消息                  |
| `Ctrl/Cmd+.` 或 `Esc`      | 取消正在发送的 HTTP 请求或正在连接的 WebSocket                  |
| `Ctrl/Cmd+1` / `Ctrl/Cmd+2` | 切换到集合 / 历史侧栏                                          |
| `Ctrl/Cmd+3`               | 打开环境管理                                                    |
| `Ctrl/Cmd+I`               | 打开导入对话框                                                  |

## 日志

WireReq 会把警告和错误写入 `<用户数据目录>/wirereq.log`，与 `workspace.json` 位于同一目录。日志文件超过 1 MB 时轮转，最多保留 3 个备份和 14 天。日志不会记录请求体、响应体、Header 值、Token、API Key、密钥值或完整 URL。如果文件日志初始化失败，WireReq 会退回输出到 stderr。

## 贡献

欢迎提交小修复和文档改进；较大的改动请先开 issue 讨论。

## 许可证

[MIT](LICENSE)
