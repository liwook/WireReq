# Changelog

## 0.8.2

### 新功能

- 更新弹窗重做：版本说明改用 MyGo 原生 Markdown 渲染，标题、列表、加粗、行内代码与链接清晰呈现；弹窗加宽并调整为「应用图标 + 版本徽章 + 说明卡片 + 操作区」布局。

### 优化

- 自动保存改为 500ms 防抖并移出 UI 线程：请求体与响应体只按编辑器版本号、响应变体 ID 比对变化，按键时的变更检测从约 15.7ms 降至约 1ms；工作区 JSON 编码与磁盘写入在后台 goroutine 完成，写盘失败提示以及关窗、更新重启前的同步补写保持不变。
- 启动时只读取一次 `workspace.json`（此前偏好初始化和主界面会重复解析 4 次），冷启动更快。
- 偏好设置并入统一的自动保存：主题、语言、强调色等改动在停止操作 500ms 后异步落盘；面板宽度继续使用独立防抖，拖动分隔线时不再重建工作区快照。

### 修复

- 修复切换英文界面后文案不生效的问题：消息目录的语言现在跟随应用语言设置，选择 English 后菜单与设置文案立即切换并持久化。

### 兼容性

- 工作区 `schemaVersion` 仍为 3，v0.8.1 工作区可直接读取；CLI 与请求数据格式不变。
- 内部整理：`internal/appui` 源文件与测试文件各由 38 个合并精简为 24 个，对话框状态、三协议标签页、请求与响应字段收敛为子结构体，不改变外部行为。

## 0.8.1

### 新功能

- gRPC 支持服务器流、客户端流与双向流：一元与服务器流保持一次调用并实时展示响应；客户端流与双向流改为会话式交互，调用后逐条发送消息并展示 `↑ 已发送 / ↓ 已接收` 时间线，支持「结束流」「取消」与「发送后清空输入」开关。
- 方法下拉选项恢复为纯方法名，选中后在方法栏下方显示本地化的流类型标签（一元 / 服务器流 / 客户端流 / 双向流），客户端流与双向流附带输入提示。
- gRPC Proto 信息面板的 Package 名称支持选中复制，服务器 URL / 路径等标签按内容宽度紧凑显示。

### 优化

- gRPC 协议选择器重做：收起态按内容宽度显示开锁 `gRPC` 或绿色闭锁 `gRPCs`，展开菜单紧凑列出带锁图标的 `gRPC` / `gRPC TLS`，使用中性高亮。
- 集合侧栏与导出弹窗的 `gRPC` 方法徽章增加独立配色。
- gRPC 连接失败时显示本地化中文提示，不再直接暴露英文原始网络错误。

### 兼容性

- 工作区格式与 CLI `send` 保持兼容；gRPC 引擎新增流式回调与交互式 `StreamSession` API。

## 0.8.0

### 新功能

- 新增 gRPC 工作区：支持服务端反射（`grpc.reflection.v1` / `v1alpha` 自动回退）与本地 `.proto` 文件（含依赖目录）两种 Proto 来源，反射地址可与调用地址分开配置；自动发现并缓存服务与方法，方法以下拉形式按 `Service/Method` 展示并标注 `(Unary)` / `(Stream)`。
- 支持一元（Unary）调用、请求消息 JSON、Metadata、TLS / 跳过证书校验 / CA 证书，以及响应状态码与 Header / Trailer 展示；Proto 配置通过「添加 Proto」弹窗完成，主界面以「Proto 信息 / Proto 数据源」卡片展示当前配置，仅保存文件路径，运行时读取而不写入工作区。
- gRPC 请求纳入 headless CLI：`list`、`get`、`schema`、`send` 均可识别并发送；新增 `--proto <file>`、`--proto-path <dir>`、`--reflection`、`--plaintext`，鉴权字段会映射为 gRPC metadata，密钥仍只通过 `--env-var` 显式注入。
- 新建菜单新增「gRPC 请求」，集合侧栏以 `GRPC` 标识，搜索支持 `GRPC` 关键字。

### 优化

- 地址栏左侧采用 `gRPC / gRPC TLS` 紧凑下拉切换明文与 TLS；本地文件选择器只读选择 `.proto` 文件与依赖目录。
- 修复 Windows 下 `localhost` 优先解析到 IPv6 `::1` 时 gRPC 退避约 11 秒的问题，改用系统 Happy Eyeballs 后约 14 ms。
- 更新 CLI 说明与 Agent 规则，明确 `send` 支持 HTTP / GraphQL / gRPC，WebSocket 请在 GUI 中使用。
- 工作区 schema 升级到 v3，v2 文件加载时自动迁移，无需手动处理。

### 兼容性

- 工作区 `schemaVersion` 从 2 升级为 3，旧工作区自动迁移并保留备份；CLI 仍输出 UTF-8 单行 JSON。
- cURL / Postman / OpenAPI 导出会跳过 gRPC 请求并在摘要中提示；gRPC 目前仅支持一元调用，不含流式方法与 `.proto` 文件导入。

## 0.7.1

### 新功能

- GraphQL 请求在集合侧栏显示紫色 `GQL` 徽章（URL 栏仍显示真实的 HTTP 方法 `POST`），侧栏搜索支持 `GQL` 关键字。
- GraphQL 的 Query 与 Variables 编辑区改为可拖动的上下分栏，默认 65% / 35%，双击分隔线可复位；两者同时可见，便于对照查询中的 `$变量` 与变量值。

### 优化

- 响应状态栏改用 `Surface` 底色与 `BorderStrong` 下边框，请求与响应的分界更清晰；边界只保留一条真实可拖的分割线，悬停或拖动时高亮。
- 拖动面板分割线时，工作区保存改为 400 ms 防抖（窗口关闭时补存），消除拖动卡顿。
- 清理未使用的图标、样式与辅助函数，消除 IDE 的 `unused` 提示。

### 兼容性

- 工作区文件格式保持 `schemaVersion: 2`，无需迁移；CLI 行为不变。
- GraphQL 内部 Query / Variables 的分栏比例为界面状态，不写入工作区，重启后恢复默认 65% / 35%。

## 0.7.0

### 新功能

- 新增 GraphQL 请求支持：新建菜单提供「GraphQL 请求」独立入口，也可将已有 HTTP 请求的 Body 类型切换为 GraphQL（自动设为 `POST`）。
- 独立的 Query、Variables（JSON）、Operation Name 编辑区，带 GraphQL / JSON 语法高亮；复用现有 HTTP 鉴权、环境变量插值、取消、响应查看、保存的响应变体与历史记录。
- 发送时先对 Query / Variables / Operation Name 做 `{{变量}}` 插值，再统一合成 `application/json` 请求体；空查询或非法 JSON 变量会给出明确错误提示。
- GraphQL 请求纳入 headless CLI：`list`、`get`、`schema`、`send` 均可识别并发送，环境变量与凭据注入沿用现有约定。
- 导入导出：Postman Collection v2.1 的 `graphql` 请求体改为完整导入并可对称导出；cURL 与 OpenAPI 导出会生成合成后的 JSON 请求体，导出前对 variables 中的敏感字段脱敏。

### 优化

- 新建菜单新增 GraphQL 语义图标；新增界面文案同步到中英文 MyGo catalog。

### 兼容性

- 工作区文件格式保持 `schemaVersion: 2`，GraphQL 字段为可选扩展，旧工作区无需迁移；CLI 仍输出 UTF-8 单行 JSON。
- GraphQL 目前按 HTTP POST + `application/json` 发送，不含 schema 自省与字段补全；gRPC 暂不包含在本版本。

## 0.6.3

### 新功能

- URL 中的 `{{变量}}` 在地址栏内按状态着色：已定义普通变量为中性、secret 变量为主色紫色、未定义变量为红色，编辑时即可分辨变量是否可用。
- URL 含变量时，地址栏下方实时显示当前环境解析后的实际地址；secret 变量的值打码为 `••••`，避免密钥明文出现在屏幕或截图中；行尾提供一键复制实际 URL（含真实值）。

### 优化

- 新建菜单（侧栏搜索行与标签栏右侧的「+」）改用语义化线性图标：HTTP 为地球、WebSocket 为双向箭头、新建集合为文件夹，并放宽行高、内边距与分隔线缩进。
- URL 预览由 `ui.NewMemoFunc` 派生，遵循 MyGo 原生 UI 响应式约定；补充 `Untracked` / `StaticEffects` 检查。

### 兼容性

- 工作区文件格式与 GUI 行为不变，无需迁移；CLI 仍输出 UTF-8 单行 JSON。

## 0.6.2

### 新功能

- 将 `docs/agent-cli.md` 内嵌到可执行文件，新增 `help` 子命令：不启动 GUI，以单行 JSON 输出本机程序路径、已填好路径与编码设置的 Agent 规则片段、命令速查和完整说明，供外部 AI agent 自行发现用法；安装包无需附带独立文档文件。
- 新增「设置 → 工具 → Agent 集成」页面：显示当前可执行文件路径，支持一键复制路径、复制或保存 Agent 规则片段（`wirereq-agent.md`），并提供命令速查与 Windows PowerShell 5.1 的 UTF-8 编码提示。

### 优化

- 设置导航统一改用项目的线性 SVG 图标，替换原先混用的 Unicode 字符；导航与页面名称改为「Agent 集成」。
- 文档补充 Windows PowerShell 5.1 的 UTF-8 输出编码设置说明，避免中文乱码；CLI 维持 UTF-8 单行 JSON 输出。

### 兼容性

- 工作区文件格式与 GUI 行为不变；无参启动 GUI、带子命令走 CLI 的分发方式不变。

## 0.6.1

### 修复

- 修复 v0.6.0 更新安装完成后不会自动重启应用的问题：更新器重启时传入的 `--updated` 参数此前被 headless CLI 分发误判为子命令，导致新进程直接输出用法提示后退出。现在以 `-` 开头的启动参数一律交由桌面端处理，CLI 仅识别子命令，并补充了分发回归测试。

### 发布流程

- 发布工作流新增 CI 门禁：复用 `ci.yml` 作为 `gate` job，三平台测试全部通过后才创建 draft release 并打包上传，避免测试失败时仍发布版本。

## 0.6.0

### 新功能

- 新增 headless CLI，供外部 AI agent 发现并调用桌面端已调通的请求：无参启动 GUI，带 `list`、`get`、`schema`、`send` 子命令时以单行 JSON 输出，不需要先启动 GUI 或保持窗口常驻。
- `get` 对凭据字面量脱敏，仅保留 `{{变量}}` 模板与 `secretRef`；`schema` 列出所需变量与 `--env-var` 凭据名；`send` 复用环境变量插值与 `httpengine.DoStream`，不读取系统凭据库，密钥只通过显式 `--env-var` 注入。
- 公共选项：`--data-dir <dir>`、`--env <name>`、`--env-var NAME=VALUE`（可重复）、`--timeout <duration>`。单个可执行文件同时承担 GUI 与 CLI。

### 优化

- 将 `{{变量}}` 插值下沉为无 MyGo 依赖的纯函数包 `internal/resolve`，界面层只保留变量收集与中文错误包装。
- 用户可见文案迁移到 MyGo catalog（489 条中英文案），语言切换改由 MyGo 原生 locale 机制驱动，移除自研翻译词表。

### 兼容性

- 工作区文件格式与 GUI 行为不变，无需迁移；不启动 GUI 即可直接调用 CLI，读取同一份 `workspace.json`。
- `send` 当前支持 HTTP 请求；WebSocket 请求会返回明确错误。
- Windows 下 `WireReq.exe` 仍是 GUI 子系统程序：在 PowerShell 中手动调用时需重定向 stdout（例如 `.\WireReq.exe list | Out-String`）；Bash、Python `subprocess` 与 MCP stdio 等通过管道捕获 stdout 的调用方无需额外处理。

### 文档

- 新增 `docs/agent-cli.md`，说明 agent 如何定位执行文件、凭据注入约定与 PowerShell 用法；中英文 README 同步补充 headless CLI 章节。

## 0.5.5

### 修复

- 修复英文界面下导入含异常数据的 Postman 集合时，6 条警告文案因占位符顺序重排导致的类型不匹配标记或语义颠倒；一并修正 `The 1th` 序数语法瑕疵。
- 增加译文占位符与源文案一致性校验及回归测试，防止同类问题再次出现。

### 文档

- 更新 README 界面截图，与当前界面保持一致。

## 0.5.4

### 自动更新

- 自动更新底层切换为 MyGo 官方 Updater：校验更新签名，在应用目录内替换文件，安装完成后自动重启。
- 移除 Windows PowerShell / NSIS 静默安装 helper，修复旧版本下载完成后不安装、不重启的问题。
- 保留现有中文更新界面，支持查看更新说明、下载进度、取消下载、失败重试和打开下载页面。
- 首次使用官方更新器的版本需要手动安装一次，之后即可使用内置自动更新。

## 0.5.3

### 窗口与圆角

- 新增无边框圆角窗口，标题栏和窗口控制按钮改为自绘。
- 内容区域包进整块圆角内层面板，形成外框 + 内层面板两层结构。
- 最大化时内层面板圆角和四周间距自动归零。
- 统一响应区工具栏、状态变体、侧栏搜索、环境选择、请求方法标签和参数表格样式。
- 修复窗口控制按钮默认边框导致的多余竖线。

## 0.5.2

### 更新检查

- 设置中心“关于 WireReq”页直接显示当前版本号和“检查更新”按钮。
- 检查完成后弹出独立结果弹窗，区分已是最新版本和检查失败。
- 发现新版本后，更新弹窗主按钮改为“更新”，点击后自动下载并安装。
