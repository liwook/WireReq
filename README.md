# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP, GraphQL, gRPC, and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

> **Status: v0.8.2 released.** HTTP, GraphQL, WebSocket, and OpenAPI / Postman import work end to end, with environments, authentication, saved response variants, history, keyboard shortcuts, and accessible control labels. Responses stream raw chunks, format on demand, and preview images with a Hex fallback. Self-updates use MyGo's official signed updater, which replaces app files in place and relaunches automatically, while keeping the existing Chinese update UI. v0.6.0 adds a headless CLI for AI agents and migrates UI strings to MyGo catalogs; v0.6.1 fixes automatic relaunch after an update; v0.6.2 embeds the agent guide with a `help` subcommand, adds an Agent integration settings page, and unifies settings navigation icons; v0.6.3 adds three-state URL variable highlighting and a live resolved-URL preview with masked secrets and one-click copy, and refines the new-item menu icons; v0.7.0 adds GraphQL request support (dedicated entry and body mode, Query/Variables/Operation Name editors, Postman/cURL/OpenAPI import-export, and CLI `send`); v0.7.1 adds a `GQL` sidebar badge and resizable Query/Variables split for GraphQL requests, a clearer request/response boundary, and smoother divider dragging; v0.8.0 adds a gRPC workspace and CLI support (reflection / local `.proto`, separate reflection address, unary calls, Metadata, and a TLS dropdown); v0.8.1 adds gRPC server, client, and bidirectional streaming with per-message sessions and a send/receive timeline for client and bidi streams, and redesigns the protocol selector with lock icons; v0.8.2 polishes the update dialog with native Markdown release notes, moves autosave off the UI thread with debounced writes, reads the workspace once at startup, fixes immediate language switching, and simplifies the app's internal structure. Windows, macOS, and Linux packages are published through [GitHub Releases](https://github.com/liwook/WireReq/releases).

## Startup speed at a glance

Measured with the same collection imported into all three apps:

| App | Version | Stack | `T_window` P50 | `T_full` P50 / P95 | `wait` P50 |
| --- | --- | --- | --- | --- | --- |
| **WireReq** | 0.5.5 | Go + MyGo (Native UI, no WebView2) | **145.6 ms** | ![403.4 / 442.1 ms](https://img.shields.io/badge/403.4%20%2F%20442.1%20ms-2da44e?style=flat-square) | **257.9 ms** |
| Yaak | 2026.9.1 | Tauri + Rust + React (WebView2) | 616.0 ms | ![884.8 / 896.3 ms](https://img.shields.io/badge/884.8%20%2F%20896.3%20ms-8c959f?style=flat-square) | 268.9 ms |
| ApiArk | 0.4.6 | Tauri v2 (WebView2) | 44.2 ms | ![859.5 / 871.4 ms](https://img.shields.io/badge/859.5%20%2F%20871.4%20ms-8c959f?style=flat-square) | 815.5 ms |

Metric meanings: `T_window` = launch to the first visible main window; `T_full` (primary) = launch to the fully displayed main UI (including any blank phase); `wait = T_full − T_window` = the wait after the window appears (blank phase plus detection lag). P50 / P95 are the median and 95th percentile over 10 runs (with 10 samples, P95 equals the maximum).

Test environment: Windows 11 Pro 26H2 / AMD Ryzen 5 5600 / 16 GB RAM / WebView2 151.0.4129.59, 2560×1440 (virtual display drivers present).

ApiArk shows the window fastest but stays blank for ~781 ms; on `T_full`, WireReq is ~2.1× faster with no blank phase — its 257.9 ms `wait` is the time from the first visible frame until the UI is fully settled and matches the reference (including ≤33 ms frame quantization and resets from the 3-frame stability / foreground check). The control group (WebView2 left warm) differs by <1%. See the [benchmark methodology (Chinese)](docs/benchmark.md) for metric definitions, judging rules, known limitations, and reproduction commands.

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

## What works

- **HTTP:** common methods, path and query parameters, headers, JSON/text/form/multipart/binary bodies, Bearer/Basic/API-key authentication, cancellation, redirects, cookies, raw streaming for chunked/SSE responses, and response inspection.
- **GraphQL:** a dedicated new-request entry or the GraphQL body mode on an existing HTTP request, with separate Query, Variables (JSON), and Operation Name editors; reuses HTTP auth, environment interpolation, response inspection, history, and CLI `send`; supports Postman Collection `graphql` body import/export as well as cURL and OpenAPI export.
- **gRPC:** a dedicated gRPC workspace with descriptors from server reflection (v1 / v1alpha fallback) or local `.proto` files, method discovery, unary and streaming calls (server, client, and bidirectional streaming), JSON request messages, interactive per-message sessions for client and bidirectional streaming (with clear-input-after-send and a sent/received timeline), Metadata, TLS / skip verification / CA cert, and live streaming responses with status codes and Header/Trailer display; environment interpolation and CLI `send` are supported, with CLI flags `--proto`, `--proto-path`, `--reflection`, and `--plaintext`.
- **Responses:** status line, headers, syntax-highlighted text bodies, raw streaming display, saved response variants, response-body copy and file save, a 10 MiB response limit with truncation notice, and a hexadecimal preview for binary responses.
- **Response previews:** JSON formatting toggle, automatic image previews for PNG/JPEG/GIF/WebP/BMP/SVG, and a Hex fallback when an image cannot be decoded.
- **WebSocket:** ws/wss connections with headers and comma-separated subprotocols, connect/cancel/disconnect, text/JSON and file-backed binary messages, an in-memory message stream per session, close code and reason, and environment interpolation.
- **Environments:** variables with `{{name}}` interpolation across requests, secret variables in the operating system credential store, and active-environment persistence; when the URL contains variables, the resolved address is shown live below the URL bar.
- **OpenAPI import:** OpenAPI 3.0 and 3.1 JSON or YAML from a local file or HTTP(S) URL; each operation becomes an HTTP request with server-prefixed URLs, path/query/header parameters, and JSON request-body examples.
- **Postman import:** Postman Collection v2.1 JSON from a local file or HTTP(S) URL, with automatic format detection and drag-and-drop. Folders, requests, query parameters, headers, body modes, auth inheritance, response examples, and collection variables are imported; variables create an environment, while scripts and unsupported fields are skipped with warnings.
- **Workspace:** collections, request tabs, local autosave, and request history that keeps the newest 100 records with URLs reduced to scheme/host/path and without headers, bodies, authentication material, or resolved secret values.
- **Appearance:** Simplified Chinese / English UI language, light / dark / follow-system theme, background presets, accent colors, a 60%–140% font-size slider, compact/standard density, and remembered panel sizes in the settings center.
- **General:** configurable request timeout, automatic redirects, no-cache headers, and close-window confirmation. Defaults preserve the current request behavior.
- **Updates:** Windows silent installs restart the app automatically after the installer and the old process exit; manual installs on macOS, Linux, and non-`.exe` packages show a clear manual-start hint.
- **Native UI** on Windows, macOS, and Linux.

Not planned for the current release: scripts and assertions, OAuth2 browser flows, `.proto` import, a mock server, cloud sync, and plugins.

## Headless CLI (for AI agents)

When invoked with a subcommand, WireReq runs without a GUI and prints single-line JSON, letting an external AI agent call requests you have already configured in the desktop app (no model API key required):

```sh
WireReq.exe list                  # list saved requests
WireReq.exe get <id>              # inspect a request (credentials redacted)
WireReq.exe schema <id>           # variables and credential names it needs
WireReq.exe send <id> --env-var TOKEN=...   # send an HTTP / GraphQL / gRPC request
```

Open **Settings → Tools → Agent integration** to see the exact executable path and copy or save a ready-to-paste agent rule snippet (the full guide is embedded in the executable, no separate docs file needed). `WireReq.exe help` returns the guide and usage details as single-line JSON.

Common flags: `--data-dir <dir>`, `--env <name>`, `--env-var NAME=VALUE` (repeatable), `--timeout 10s`; `send` supports HTTP, GraphQL and gRPC (use the GUI for WebSocket), with gRPC flags `--proto <file>`, `--proto-path <dir>`, `--reflection`, and `--plaintext`. The system credential store is never read; secrets come only from explicit `--env-var`. Output is single-line UTF-8 JSON; in Windows PowerShell 5.1 run `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)` before redirecting stdout (e.g. `.\WireReq.exe list | Out-String`) to avoid mojibake. PowerShell 7, macOS and Linux need no setup. See [docs/agent-cli.md](docs/agent-cli.md) for details.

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
| `Ctrl/Cmd+Enter`            | Send the current HTTP / GraphQL request, invoke gRPC, or send a WebSocket message when connected |
| `Ctrl/Cmd+.` or `Esc`       | Cancel the HTTP / gRPC request being sent or the WebSocket being connected |
| `Ctrl/Cmd+1` / `Ctrl/Cmd+2` | Switch to the collections / history sidebar                       |
| `Ctrl/Cmd+3`                | Open the environment manager                                      |
| `Ctrl/Cmd+I`                | Open the import dialog                                            |

## Logging

WireReq writes warnings and errors to `<UserDataDir>/wirereq.log`, the same directory as `workspace.json`. The log rotates at 1 MB, keeps up to 3 backups, and retains files for 14 days. Logs never contain request or response bodies, header values, tokens, API keys, secret values, or full URLs. If file logging cannot be initialized, WireReq falls back to stderr.

## Contributing

Small fixes and documentation improvements are welcome. For larger changes, please open an issue first. 

## License

[MIT](LICENSE)
