# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

> **Status: v0.5.5 released.** HTTP, WebSocket, and OpenAPI / Postman import work end to end, with environments, authentication, saved response variants, history, keyboard shortcuts, and accessible control labels. Responses stream raw chunks, format on demand, and preview images with a Hex fallback. Self-updates use MyGo's official signed updater, which replaces app files in place and relaunches automatically, while keeping the existing Chinese update UI. v0.5.5 fixes misordered placeholders in English Postman import warnings. Windows, macOS, and Linux packages are published through [GitHub Releases](https://github.com/liwook/WireReq/releases).

## Preview


| HTTP requests                                           | Authentication                                          |
| ------------------------------------------------------- | ------------------------------------------------------- |
| ![WireReq HTTP workspace](docs/screenshots/m2-http.png) | ![Bearer token authentication](docs/screenshots/m2-auth.png) |


| Environment manager                                         | Request history                                     |
| ----------------------------------------------------------- | --------------------------------------------------- |
| ![WireReq environment manager](docs/screenshots/m2-env.png) | ![WireReq history](docs/screenshots/m2-history.png) |

The WebSocket workspace:

![WireReq WebSocket workspace](docs/screenshots/m3-ws.png)

The OpenAPI import dialog:

![WireReq OpenAPI import](docs/screenshots/m4-import.png)

## Startup speed benchmark (vs Yaak / ApiArk)

WireReq aims to be ready as soon as it opens. The primary metric is therefore **the fully displayed main UI**, not process creation or the first window frame. The start point is uniformly "process launch" (excluding OS double-click overhead), all three apps use the same judging logic, and each is compared against **its own** fully-loaded reference — so the method is framework-independent.

| Metric | Definition |
| --- | --- |
| `T_window` | Launch to the first visible main window (reference only; may still be a white screen or blank content) |
| `T_first_content` | First non-white, structured frame after the last blank frame (end of the white screen) |
| `T_full` (primary) | Launch to the moment the main UI is **fully drawn, with no splash/blank/loading indicator, matching a calibrated "fully loaded" reference screenshot and visually stable** — the entire white-screen phase is included |
| `wait` | `T_full - T_window`, wait after the window appears until the UI is complete (including blank / loading and detection lag) |
| `settle` | `T_full - T_first_content`, margin from first content to full stability (including inherent detection lag) |

> `T_interactive` (first responsive interaction) is not implemented yet; it is only a future extension.

**How it is judged:**

1. Calibrate: `bench_startup.py --calibrate` waits automatically until a **non-blank, stable UI** appears, then settles 2 more seconds before saving the 160×100 grayscale client area as `tools/references/<name>.png` and the client size as `<name>.size` (so long white screens never get calibrated against the blank frame).
2. Measure: grab the client area at ~30 fps, downscale to 160×100 grayscale, and require **all** of the following on a qualifying frame:
   - Not blank: grayscale stddev ≥ 3 (rejects solid white / solid color);
   - Matches reference: full-image mean diff ≤ 18/255 and central 50% diff ≤ 12/255 (so a centered spinner is not diluted by the average);
   - Structurally complete: edge density ≥ 60% of the reference's (rejects "white background + small logo" splash screens, whose variance and color diff can both be low);
   - Stable: frame-to-frame diff < 1/255.
   `T_full` requires **3 consecutive qualifying frames** and uses the actual timestamp of the first of those frames (not "frame count ÷ fps"). The script keeps the target window topmost, activates it, and checks that it is the foreground window; a failed foreground check resets the stability counter, making it conservative for apps with dialogs or focus contention. Pass `--evidence` to save the `T_full`-frame screenshot (off by default). Thresholds can be tuned with `--ref-tol`, `--center-tol`, and `--edge-ratio`.

**Conditions and known limitations:**

- Same machine, OS version, High-performance power plan, resolution, and DPI scaling; enable Focus Assist / Do Not Disturb; run on AC power. If an app shows its own centered dialog or startup notice, use `--evidence` for manual review.
- **Data size is not equalized**: measurements use each app's own current workspace data (see "Data" below). This is the largest confounder — WireReq's startup loading (workspace read, credential-store access, signal construction) grows roughly linearly with collection size, so it is the most sensitive to this variable. For strict attribution, import the same collection into all three apps before measuring.
- Window size follows each app's remembered size, not forced to a common value (see "Client" below); each app is calibrated and measured at the same size, references are normalized to 160×100, and the CSV records the actual size.
- Go offline or block update domains to remove startup auto-update noise (WireReq's background update check does not block the UI).
- **Cold start**: terminate all processes of the app under test (including tray helpers and child processes) and wait ≥5 s (`--cold-settle`, default 5). Yaak and ApiArk use Tauri with the system WebView2 on Windows; the primary run also terminates all `msedgewebview2.exe` (`--kill-webview2`, worst case; affects other WebView2 apps; use a dedicated test machine) to clear the shared runtime cache, with a control group without that flag. WireReq uses MyGo's Native UI (drawn in Go on the GPU, no WebView2), so this step does not apply to it.
- **Warm start**: quit the app normally and relaunch immediately; `wait_for_exit` times out with an abort rather than letting a single-instance lock turn "waking an existing window" into a warm-start measurement.
- Suite mode (`--suite`) rotates the order in the config each round to offset disk-cache effects, with 1 discarded warm-up plus 10 measured runs per app.
- Report P50, P95, and min/max in milliseconds to one decimal, and keep the raw CSV. **With 10 samples P95 equals the maximum, so it is not a robust percentile**; raise `--rounds` to 31+ for a reliable P95. Medians are not additive, so `wait` P50 usually differs from `T_full` P50 minus `T_window` P50. WireReq's `wait` is mostly inherent detection lag (30 fps quantization + 3-frame stability + foreground check), not a white screen — see `T_first_content` and `settle`. Do not substitute vendor claims such as "< 2 s" for measurements.

**Run (Windows, Python 3.9+, all through the single `tools/bench_startup.py`):**

```sh
python -m pip install mss pillow   # install into the same interpreter that runs the script

# 1) Edit tools/apps.json with the exe / kill for each app on your machine (webview2 marks WebView2 apps)

# 2) Calibrate once per app
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --calibrate
python tools/bench_startup.py --name Yaak    --exe "C:\Path\To\Yaak.exe"    --kill Yaak.exe    --calibrate
python tools/bench_startup.py --name ApiArk  --exe "C:\Path\To\ApiArk.exe"  --kill ApiArk.exe  --calibrate

# 3) Interleaved measurement (1 warm-up + 10 runs; suite clears WebView2 by default)
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --out-dir results

# 4) Control group: keep WebView2 warm (closer to a typical user machine)
python tools/bench_startup.py --suite tools/apps.json --rounds 10 --warmup 1 --no-kill-webview2 --out-dir results/control

# 5) Warm start / single app: --mode warm; add --evidence for manual screenshot review
python tools/bench_startup.py --name WireReq --exe "C:\Path\To\WireReq.exe" --kill WireReq.exe --mode warm --runs 10
```

Results go to `results/<name>.csv` (and `results/control/`), with `T_window` / `T_first_content` / `T_full` / `wait` / `settle` / `ref_diff` / `client_size` columns; with `--evidence`, the `T_full`-frame screenshot is saved to `results/evidence/<name>/`.

**Measured results (2026-12-23, interleaved 1 warm-up + 10 runs, each app with its own current workspace data):**

Environment: Windows 11 Pro 22631 / Intel i3-10105 / 16 GB RAM / WebView2 159.0.4402.78 (used only by Yaak / ApiArk). Client sizes: WireReq 1287×792, Yaak 1389×479, ApiArk 1280×800. Data: WireReq `workspace.json` ~772 KB; Yaak `db.sqlite` ~725 KB (plus ~4 MB WAL); ApiArk no open collection.

Primary (cold start; WebView2 runtime cleared each round for Yaak / ApiArk):

| App | Version | Stack | `T_window` P50 | `T_first_content` P50 | `T_full` P50 / P95 | `wait` P50 | `settle` P50 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| WireReq | 0.5.5 | Go + MyGo (Native UI, no WebView2) | 1051 ms | 1051 ms | **1332 / 1488 ms** | 276 ms | 276 ms |
| Yaak | 2026.9.1 | Tauri + Rust + React (WebView2) | 3806 ms | 4149 ms | **4251 / 4734 ms** | 437 ms | 46 ms |
| ApiArk | 0.4.6 | Tauri v2 (WebView2) | 849 ms | 4161 ms | **4326 / 4694 ms** | 3486 ms | 174 ms |

Control group (WebView2 left warm): WireReq `T_full` P50 = 1359 ms, Yaak = 4228 ms, ApiArk = 4321 ms (10 runs each, see `results/control/`), close to the primary run — WebView2 runtime cold vs. warm has little effect on this machine.

Key takeaway: ApiArk shows the window fastest (849 ms) but stays blank for `T_first_content - T_window ≈ 3312 ms` before content appears, reaching full UI at ~4.33 s (the white screen shown above); Yaak is slow before its window even appears (~3.81 s); WireReq starts no WebView2, has `T_first_content = T_window` (no white screen), and its 276 ms `wait` is almost entirely detection lag. **Reporting only `T_window` would wrongly conclude ApiArk is fastest; `T_full` is what the user experiences.** Raw CSVs are in `results/*.csv`; results vary with hardware, data size, and system load — re-run the steps above to reproduce.

## What works

- **HTTP:** common methods, path and query parameters, headers, JSON/text/form/multipart/binary bodies, Bearer/Basic/API-key authentication, cancellation, redirects, cookies, raw streaming for chunked/SSE responses, and response inspection.
- **Responses:** status line, headers, syntax-highlighted text bodies, raw streaming display, saved response variants, response-body copy and file save, a 10 MiB response limit with truncation notice, and a hexadecimal preview for binary responses.
- **Response previews:** JSON formatting toggle, automatic image previews for PNG/JPEG/GIF/WebP/BMP/SVG, and a Hex fallback when an image cannot be decoded.
- **WebSocket:** ws/wss connections with headers and comma-separated subprotocols, connect/cancel/disconnect, text/JSON and file-backed binary messages, an in-memory message stream per session, close code and reason, and environment interpolation.
- **Environments:** variables with `{{name}}` interpolation across requests, secret variables in the operating system credential store, and active-environment persistence.
- **OpenAPI import:** OpenAPI 3.0 and 3.1 JSON or YAML from a local file or HTTP(S) URL; each operation becomes an HTTP request with server-prefixed URLs, path/query/header parameters, and JSON request-body examples.
- **Postman import:** Postman Collection v2.1 JSON from a local file or HTTP(S) URL, with automatic format detection and drag-and-drop. Folders, requests, query parameters, headers, body modes, auth inheritance, response examples, and collection variables are imported; variables create an environment, while scripts and unsupported fields are skipped with warnings.
- **Workspace:** collections, request tabs, local autosave, and request history that keeps the newest 100 records with URLs reduced to scheme/host/path and without headers, bodies, authentication material, or resolved secret values.
- **Appearance:** Simplified Chinese / English UI language, light / dark / follow-system theme, background presets, accent colors, a 60%–140% font-size slider, compact/standard density, and remembered panel sizes in the settings center.
- **General:** configurable request timeout, automatic redirects, no-cache headers, and close-window confirmation. Defaults preserve the current request behavior.
- **Updates:** Windows silent installs restart the app automatically after the installer and the old process exit; manual installs on macOS, Linux, and non-`.exe` packages show a clear manual-start hint.
- **Native UI** on Windows, macOS, and Linux.

Not planned for the current release: scripts and assertions, OAuth2 browser flows, GraphQL/gRPC, a mock server, cloud sync, and plugins.

## Development

Requirements:

- Go 1.27.5 or newer. The module declares the toolchain it needs and Go can download it automatically (`GOTOOLCHAIN=auto` is the default).
- No Node.js or Bun is needed; this is a native UI project.

The MyGo CLI is pinned in `go.mod` as a Go tool. Run it with `go tool mygo`; there is no need to install a global `mygo` binary.

```sh
go tool mygo dev        # develop with live reload
go test ./... -cover    # headless UI, unit tests, and coverage
go tool mygo vet .      # Go and MyGo native-UI checks
go tool mygo build      # package the app for this machine
```

CI runs formatting checks, tests with a coverage summary, `go vet`, MyGo vet, and a build on Linux, macOS, and Windows.

To publish a release, make sure the version in `mygo.json` matches the tag, then push a `v*` tag and GitHub Actions packages Windows, macOS, and Linux and creates the GitHub Release:

```sh
git tag vX.Y.Z
git push origin main
git push origin vX.Y.Z
```

## Keyboard shortcuts

`Ctrl` on Windows and Linux; `Cmd` on macOS:

| Shortcut                    | Action                                                             |
| --------------------------- | ------------------------------------------------------------------ |
| `Ctrl/Cmd+N`                | New request                                                        |
| `Ctrl/Cmd+Enter`            | Send the current HTTP request; send a WebSocket message when connected |
| `Ctrl/Cmd+.` or `Esc`       | Cancel the HTTP request being sent or the WebSocket being connected |
| `Ctrl/Cmd+1` / `Ctrl/Cmd+2` | Switch to the collections / history sidebar                       |
| `Ctrl/Cmd+3`                | Open the environment manager                                      |
| `Ctrl/Cmd+I`                | Open the import dialog                                            |

## Logging

WireReq writes warnings and errors to `<UserDataDir>/wirereq.log`, the same directory as `workspace.json`. The log rotates at 1 MB, keeps up to 3 backups, and retains files for 14 days. Logs never contain request or response bodies, header values, tokens, API keys, secret values, or full URLs. If file logging cannot be initialized, WireReq falls back to stderr.

## Contributing

Small fixes and documentation improvements are welcome. For larger changes, please open an issue first. 

## License

[MIT](LICENSE)
