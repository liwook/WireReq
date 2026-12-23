# WireReq

[English](README.md)

WireReq 是一个用 Go 编写、基于 [MyGo](https://github.com/egoist/mygo) 原生界面的桌面 API 客户端，面向 HTTP 和 WebSocket 调试。目标是启动快、界面直接，并让请求数据留在本机。

> **当前状态：v0.5.5 已发布。** HTTP、WebSocket 和 OpenAPI / Postman 导入已经端到端可用，并支持环境变量、鉴权、保存的响应变体、历史记录、快捷键和界面无障碍标签。响应支持原始流式展示、按类型自动格式化与图片自动预览，并提供 Hex 回退。自动更新使用 MyGo 官方签名更新器，在应用目录内替换文件并自动重启，同时保留现有中文更新界面。v0.5.5 修复了英文界面下 Postman 导入警告文案占位符错位的问题。Windows、macOS 和 Linux 安装包通过 [GitHub Releases](https://github.com/liwook/WireReq/releases) 发布。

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

## 启动速度测试（对比 Yaak / ApiArk）

WireReq 的目标是「打开即完整可用」。因此主指标不是进程创建或窗口弹出，而是**主界面完整显示**。起点统一为「启动进程」（不含操作系统的双击/图标点击开销），三款应用用同一套判定逻辑，各自与自己的「完全加载态」比对，因此与 UI 框架无关。

| 指标 | 定义 |
| --- | --- |
| `T_window` | 从启动进程到出现可见主窗口（参考值；此时可能仍是白屏或空白内容） |
| `T_first_content` | 最后一次空白帧之后，首次出现非白且有结构的画面（白屏结束） |
| `T_full`（主指标） | 从启动进程到主界面**完整绘制、无启动页/白屏/加载动画，且与「完全加载」参考截图一致并稳定**——白屏时间全部计入其中 |
| `wait` | `T_full - T_window`，窗口弹出后到完整显示的等待（含白屏 / 加载及判定滞后） |
| `settle` | `T_full - T_first_content`，内容出现后到完全稳定的余量（含判定方法固有滞后） |

> `T_interactive`（首次交互有响应）尚未实现，仅作为后续扩展方向。

**判定方式：**

1. 标定：`bench_startup.py --calibrate` 启动应用，自动等待**非白屏且画面稳定**后再等待 2 秒，截取客户区保存为参考图 `tools/references/<name>.png`（160×100 灰度），同时记录客户区尺寸到 `<name>.size`。长白屏应用也不会把白屏存成参考图。
2. 测量：以约 30 fps 抓取客户区并缩放到 160×100 灰度，同时满足以下全部条件才计入一次合格帧：
   - 非空白：灰度标准差 ≥ 3（排除纯白 / 纯色屏）；
   - 与参考图一致：全图平均像素差 ≤ 18/255、中心 50% 区域差 ≤ 12/255（防止中心加载动画被全图均值稀释）；
   - 结构完整：边缘密度 ≥ 参考图的 60%（排除「白底 + 小 logo」启动页，这类页面方差与色差都可能很低）；
   - 画面稳定：帧间变化 < 1/255。
   需要**连续 3 帧全部合格**才判定 `T_full`，取这 3 帧中第一帧的实际时间戳（不是「帧数 ÷ fps」）。脚本持续将目标窗口置顶、激活并校验其为前台窗口，避免被其他窗口遮挡；前台校验失败会重置稳定帧计数，对带弹窗或频繁争抢焦点的应用更保守。加 `--evidence` 才保存 `T_full` 对应帧的截图（默认关闭）。阈值可用 `--ref-tol` / `--center-tol` / `--edge-ratio` 调整。

**测试条件与已知限制：**

- 同一台机器、系统版本、高性能电源模式、固定分辨率与 DPI 缩放；开启「专注助手 / 勿扰模式」、接电源。若某应用自带居中弹窗或启动提示，可用 `--evidence` 保存截图人工复核。
- **数据规模未统一**：实测使用各应用自身当前工作区数据（见下表「数据量」列）。这是本次对比最大的混淆变量——WireReq 的启动加载（工作区读取、凭据库访问、信号构造）随集合规模近似线性增长，对数据量最敏感。要严格归因，应给三款应用导入同一份集合后再测。
- 窗口尺寸按各应用自身 remembered 尺寸，未强行统一（见下表「客户区」列）；每款应用标定与测量保持同一尺寸，参考图按 160×100 归一化，CSV 记录实际尺寸。
- 断网或屏蔽更新域名，排除启动时自动更新检查的噪声（WireReq 的后台更新检查不阻塞界面）。
- **冷启动**：结束被测应用全部进程（含托盘常驻和子进程），等待 ≥5 秒（`--cold-settle`，默认 5）。Yaak 与 ApiArk 基于 Tauri，在 Windows 上使用系统 WebView2；主口径额外结束所有 `msedgewebview2.exe`（`--kill-webview2`，最坏情况，会影响其他 WebView2 应用，建议在专用测试机执行）以排除共享运行时缓存，并另附不带该参数的对照组。WireReq 用 MyGo 的 Native UI（Go 自绘、GPU 渲染，不启动 WebView2），无此步骤。
- **热启动**：正常退出应用后立即启动；`wait_for_exit` 超时会直接中止，避免单实例锁把「唤醒已有窗口」误记成热启动。
- 交错模式 `--suite` 每轮按配置中的顺序轮换（抵消磁盘缓存影响），每款应用先做 1 次不计入结果的预热，再测 10 次。
- 统计 P50、P95 与 min/max，单位毫秒保留 1 位小数，并保留原始 CSV。**10 次样本下 P95 等于最大值，不宜当作稳健分位数**；需要可靠 P95 请把 `--rounds` 提到 31 以上。中位数不可相加，因此 `wait` 的 P50 通常不等于 `T_full` 与 `T_window` 两个 P50 之差。WireReq 的 `wait` 主要是判定方法的固有滞后（30 fps 量化 + 3 帧稳定 + 前台校验），并非白屏——见 `T_first_content` 与 `settle`。不要用厂商宣传的「< 2 秒」代替实测。

**运行（Windows，Python 3.9+，全部通过 `tools/bench_startup.py` 一个脚本）：**

```sh
python -m pip install mss pillow   # 装到与运行脚本相同的解释器

# 1) 编辑 tools/apps.json，填入本机三款应用的 exe / kill（webview2 标明是否用 WebView2）

# 2) 标定参考图（每款应用一次）
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --calibrate
python tools/bench_startup.py --name Yaak    --exe "C:\Path\To\Yaak.exe"    --kill Yaak.exe    --calibrate
python tools/bench_startup.py --name ApiArk  --exe "C:\Path\To\ApiArk.exe"  --kill ApiArk.exe  --calibrate

# 3) 交错测量（1 次预热 + 10 次；suite 模式默认每轮清 WebView2）
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --out-dir results

# 4) 对照组：不杀 WebView2（更接近真实用户机器的热运行时）
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --no-kill-webview2 --out-dir results/control

# 5) 热启动 / 单应用独立运行：--mode warm；需人工复核时加 --evidence
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --mode warm --runs 10
```

结果写入 `results/<name>.csv`（及 `results/control/`），含 `T_window` / `T_first_content` / `T_full` / `wait` / `settle` / `ref_diff` / `client_size` 各列；加 `--evidence` 时 `T_full` 对应帧截图保存在 `results/evidence/<name>/`。

**实测结果（2026-12-23，交错 1 次预热 + 10 次，各应用使用自身当前工作区数据）：**

环境：Windows 11 专业版 22631 / Intel i3-10105 / 16 GB RAM / WebView2 159.0.4402.78（仅 Yaak / ApiArk 使用）。客户端尺寸：WireReq 1287×792、Yaak 1389×479、ApiArk 1280×800。数据量：WireReq `workspace.json` 约 772 KB；Yaak `db.sqlite` 约 725 KB（另有约 4 MB WAL）；ApiArk 无已打开集合。

主口径（冷启动，Yaak / ApiArk 每轮清除 WebView2 运行时）：

| 应用 | 版本 | 架构 | `T_window` P50 | `T_first_content` P50 | `T_full` P50 / P95 | `wait` P50 | `settle` P50 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| WireReq | 0.5.5 | Go + MyGo (Native UI，无 WebView2) | 1051 ms | 1051 ms | **1332 / 1488 ms** | 276 ms | 276 ms |
| Yaak | 2026.9.1 | Tauri + Rust + React (WebView2) | 3806 ms | 4149 ms | **4251 / 4734 ms** | 437 ms | 46 ms |
| ApiArk | 0.4.6 | Tauri v2 (WebView2) | 849 ms | 4161 ms | **4326 / 4694 ms** | 3486 ms | 174 ms |

对照组（不杀 WebView2，热运行时）：WireReq `T_full` P50 = 1359 ms、Yaak = 4228 ms、ApiArk = 4321 ms（各 10 次，见 `results/control/`），与主口径接近，说明该机上 WebView2 冷/热运行时对结果影响不大。

关键结论：ApiArk 窗口弹出最快（849 ms），但白屏 `T_first_content - T_window ≈ 3312 ms` 后才出现内容，到完整显示约 4.33 s（即上文那张白屏图）；Yaak 慢在窗口出现之前（约 3.81 s）；WireReq 不启动 WebView2，`T_first_content = T_window`（无白屏），`wait` 的 276 ms 几乎全是判定滞后而非白屏。因此**只报 `T_window` 会得出 ApiArk 最快的错误结论，`T_full` 才是用户体感**。原始数据见 `results/*.csv`；换机器、数据量或系统负载后结果会变化，请按上面步骤重新测量。

## 当前已实现

- **HTTP：** 常用方法、路径和查询参数、请求头、JSON/文本/表单/multipart/二进制请求体、Bearer/Basic/API Key 鉴权、取消、重定向、Cookie、chunked/SSE 原始流式展示和响应查看。
- **响应：** 状态栏、响应头、带语法高亮的文本响应体、原始流式展示、保存的响应变体、响应正文的复制与保存文件、10 MiB 响应上限和截断提示，以及二进制响应的十六进制预览。
- **响应预览：** JSON 格式化切换、PNG/JPEG/GIF/WebP/BMP/SVG 自动图片预览，以及图片解码失败时的 Hex 回退。
- **WebSocket：** ws/wss 连接、请求头和逗号分隔的子协议、连接/取消/断开、文本/JSON 和通过文件路径发送的二进制消息、每次会话内存中的消息流、关闭码和关闭原因，以及环境变量插值。
- **环境：** 支持 `{{名称}}` 插值的环境变量、保存在操作系统凭据存储中的密钥变量，以及当前环境的持久化。
- **OpenAPI 导入：** 从本地文件或 HTTP(S) URL 导入 OpenAPI 3.0/3.1 的 JSON 或 YAML；每个操作生成为一个 HTTP 请求，并带上 servers 前缀 URL、路径/查询/请求头参数和 JSON 请求体示例。
- **Postman 导入：** 从本地文件或 HTTP(S) URL 导入 Postman Collection v2.1 JSON，支持自动识别格式和拖放。会映射文件夹、请求、查询参数、请求头、请求体、鉴权继承、响应示例和集合变量；变量会创建环境，脚本和暂不支持的字段会跳过并给出提示。
- **工作区：** 集合、请求标签页、本地自动保存，以及最近 100 条请求历史；历史 URL 只保留 scheme/host/path，且不保存请求头、请求体、鉴权信息或已解析敏感值。
- **外观设置：** 支持简体中文 / English 界面语言、浅色 / 深色 / 跟随系统主题、背景预设、主色选择、60%–140% 字体大小、紧凑 / 标准密度，以及面板宽度记忆。
- **通用设置：** 支持配置请求超时、自动跟随重定向、无缓存头和关闭窗口确认；默认值保持当前请求行为。
- **更新：** Windows 静默安装完成后，会在安装器和旧进程退出后自动重启；macOS、Linux 和非 `.exe` 安装包会提示手动启动新版本。
- **原生界面：** 支持 Windows、macOS 和 Linux。

当前版本暂不包含：脚本和断言、OAuth2 浏览器授权、GraphQL/gRPC、Mock Server、云同步和插件系统。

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
