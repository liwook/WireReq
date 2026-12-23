# 启动速度测试（对比 Yaak / ApiArk）

[返回 README](../README.zh-CN.md)

WireReq 的目标是「打开即完整可用」。因此主指标不是进程创建或窗口弹出，而是**主界面完整显示**。起点统一为「启动进程」（不含操作系统的双击/图标点击开销），三款应用用同一套判定逻辑，各自与自己的「完全加载态」比对，因此与 UI 框架无关。

## 指标

| 指标 | 定义 |
| --- | --- |
| `T_window` | 从启动进程到出现可见主窗口（参考值；此时可能仍是白屏或空白内容） |
| `T_first_content` | 最后一次空白帧之后，首次出现非白且有结构的画面（白屏结束） |
| `T_full`（主指标） | 从启动进程到主界面**完整绘制、无启动页/白屏/加载动画，且与「完全加载」参考截图一致并稳定**——白屏时间全部计入其中 |
| `wait` | `T_full - T_window`，窗口弹出后到完整显示的等待（含白屏 / 加载及判定滞后） |
| `settle` | `T_full - T_first_content`，内容出现后到完全稳定的余量（含判定方法固有滞后） |

> `T_interactive`（首次交互有响应）尚未实现，仅作为后续扩展方向。

## 判定方式

1. 标定：`bench_startup.py --calibrate` 启动应用，自动等待**非白屏且画面稳定**后再等待 2 秒，截取客户区保存为参考图 `tools/references/<name>.png`（160×100 灰度），同时记录客户区尺寸到 `<name>.size`。长白屏应用也不会把白屏存成参考图。
2. 测量：以约 30 fps 抓取客户区并缩放到 160×100 灰度，同时满足以下全部条件才计入一次合格帧：
   - 非空白：灰度标准差 ≥ 3（排除纯白 / 纯色屏）；
   - 与参考图一致：全图平均像素差 ≤ 18/255、中心 50% 区域差 ≤ 12/255（防止中心加载动画被全图均值稀释）；
   - 结构完整：边缘密度 ≥ 参考图的 60%（排除「白底 + 小 logo」启动页，这类页面方差与色差都可能很低）；
   - 画面稳定：帧间变化 < 1/255。
   需要**连续 3 帧全部合格**才判定 `T_full`，取这 3 帧中第一帧的实际时间戳（不是「帧数 ÷ fps」）。脚本持续将目标窗口置顶、激活并校验其为前台窗口，避免被其他窗口遮挡；前台校验失败会重置稳定帧计数，对带弹窗或频繁争抢焦点的应用更保守。加 `--evidence` 才保存 `T_full` 对应帧的截图（默认关闭）。阈值可用 `--ref-tol` / `--center-tol` / `--edge-ratio` 调整。

## 测试条件与已知限制

- 同一台机器、系统版本、高性能电源模式、固定分辨率与 DPI 缩放；开启「专注助手 / 勿扰模式」、接电源。虚拟显示驱动或远程会话可能影响绝对耗时，复现时应保持同一显示环境。若某应用自带居中弹窗或启动提示，可用 `--evidence` 保存截图人工复核。
- **数据规模应统一**：对比时应给三款应用导入同一份集合。不同应用存储格式不同，文件体积无法按字节对齐，但启动加载的数据内容应一致。
- 窗口尺寸按各应用自身 remembered 尺寸，未强行统一；标定和测量前都会把窗口平移进屏幕可见范围以避免裁剪，参考图按 160×100 归一化，CSV 记录实际尺寸，客户区与标定尺寸不一致时直接中止该轮（需按测量尺寸重新标定）。
- `T_first_content` 每遇一次空白帧就会重置，因此是「最后一次空白帧之后」；若内容出现后再次闪白，会把该次闪白一并计入白屏时长。
- 断网或屏蔽更新域名，排除启动时自动更新检查的噪声（WireReq 的后台更新检查不阻塞界面）。
- **冷启动**：结束被测应用全部进程（含托盘常驻和子进程），等待 ≥5 秒（`--cold-settle`，默认 5）。Yaak 与 ApiArk 基于 Tauri，在 Windows 上使用系统 WebView2；主口径会在每次测量 Yaak / ApiArk 前结束所有 `msedgewebview2.exe`（仅对该应用配置 `webview2: true` 时执行；`--kill-webview2`，最坏情况，会影响其他 WebView2 应用，建议在专用测试机执行），以排除共享运行时缓存，并另附不带该参数的对照组；`wait_for_exit` 不等待 WebView2 退出。WireReq 用 MyGo 的 Native UI（Go 自绘、GPU 渲染，不启动 WebView2），无此步骤。
- **热启动**：正常退出应用后立即启动；`wait_for_exit` 超时会直接中止，避免单实例锁把「唤醒已有窗口」误记成热启动。
- 交错模式 `--suite` 每轮按配置中的顺序轮换（抵消磁盘缓存影响），每款应用先做 1 次不计入结果的预热，再测 10 次。
- 统计 P50、P95 与 min/max，单位毫秒保留 1 位小数，并保留原始 CSV。**10 次样本下 P95 等于最大值，不宜当作稳健分位数**；需要可靠 P95 请把 `--rounds` 提到 31 以上。中位数不可相加，因此 `wait` 的 P50 通常不等于 `T_full` 与 `T_window` 两个 P50 之差。WireReq 的 `wait` 主要是判定方法的固有滞后（30 fps 量化 + 3 帧稳定 + 前台校验），并非白屏——见 `T_first_content` 与 `settle`。不要用厂商宣传的「< 2 秒」代替实测。

## 运行

以下命令均在仓库根目录执行（Windows，Python 3.9+，全部通过 `tools/bench_startup.py` 一个脚本）：

```sh
python -m pip install mss pillow   # 装到与运行脚本相同的解释器

# 1) 编辑 tools/apps.json，填入本机三款应用的 exe / kill（webview2 标明是否用 WebView2）

# 2) 标定参考图（每款应用一次）
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --calibrate
python tools/bench_startup.py --name Yaak    --exe "C:\Path\To\yaak-app-client.exe" --kill yaak-app-client.exe --calibrate
python tools/bench_startup.py --name ApiArk  --exe "C:\Path\To\apiark.exe"  --kill apiark.exe  --calibrate

# 3) 交错测量（1 次预热 + 10 次；suite 模式默认每次测 Yaak / ApiArk 前清 WebView2）
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --out-dir results

# 4) 对照组：不杀 WebView2（更接近真实用户机器的热运行时）
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --no-kill-webview2 --out-dir results/control

# 5) 热启动 / 单应用独立运行：--mode warm；需人工复核时加 --evidence
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --mode warm --runs 10
```

结果写入 `results/<name>.csv`（及 `results/control/`），含 `T_window` / `T_first_content` / `T_full` / `wait` / `settle` / `ref_diff` / `client_size` 各列；加 `--evidence` 时 `T_full` 对应帧截图保存在 `results/evidence/<name>/`（`<name>` 为应用名小写，文件名如 `WireReq-full.png`，单应用与 suite 模式一致）。
