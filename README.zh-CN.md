# WireReq

[English](README.md)

WireReq 是一个用 Go 编写、基于 [MyGo](https://github.com/egoist/mygo) 原生界面的桌面 API 客户端，面向 HTTP 和 WebSocket 调试。目标是启动快、界面直接，并让请求数据留在本机。

> **当前状态：早期开发（M1）。** 原生工作区布局已经完成，目前使用内存中的示例数据。发送、连接和导入按钮要等到 HTTP、WebSocket 和 OpenAPI 阶段才会启用，目前不会发出请求，也不会保存数据。第一个版本计划为 v0.1.0。

## 界面预览

M1 阶段的界面，当前使用示例数据：

![WireReq HTTP 工作区](docs/screenshots/m1-http.png)

![WireReq WebSocket 工作区](docs/screenshots/m1-ws.png)

## v0.1 规划

- **HTTP：** 常用方法、路径和查询参数、请求头、JSON/文本/表单/multipart/文件请求体、Bearer/Basic/API Key 鉴权、取消、重定向、Cookie 和响应查看。
- **WebSocket：** ws/wss 连接、请求头、文本和二进制消息、每次会话的消息记录和关闭信息。
- **OpenAPI 导入：** 从本地文件或 URL 导入 OpenAPI 3.0 和 3.1。
- **工作区：** 集合、请求标签页、环境和变量、本地自动保存，以及不保存敏感值的历史记录。
- **原生界面：** 支持 Windows、macOS 和 Linux，首版界面语言为中文。

v0.1 暂不包含：脚本和断言、OAuth2 浏览器授权、GraphQL/gRPC、Mock Server、云同步和插件系统。

## 路线图

| 阶段 | 内容 |
| --- | --- |
| M0 | 仓库骨架、工具链、CI |
| M1 | 使用内存示例数据的原生 UI 布局 |
| M2 | 端到端可用的 HTTP 请求 |
| M3 | WebSocket 会话 |
| M4 | OpenAPI 导入 |
| M5 | 历史、搜索、快捷键、打包和 v0.1.0 发布 |

## 开发

环境要求：

- Go 1.27.5 或更高版本。模块中声明了所需工具链，在 `GOTOOLCHAIN=auto`（默认）时 Go 会自动下载。
- 不需要 Node.js 或 Bun，这是原生界面项目。

MyGo CLI 已经通过 `go.mod` 的 tool 依赖固定版本，直接用 `go tool mygo` 调用即可，不需要全局安装 `mygo`。

```sh
go tool mygo dev      # 启动带实时重载的开发版本
go test ./...         # 无窗口 UI 测试和单元测试
go tool mygo vet .    # Go 与 MyGo 原生界面检查
go tool mygo build    # 打包本平台的程序
```

## 贡献

欢迎提交小修复和文档改进；较大的改动请先开 issue 讨论。参与方式见 [CONTRIBUTING.md](CONTRIBUTING.md)，安全问题见 [SECURITY.md](SECURITY.md)。

## 许可证

[MIT](LICENSE)
