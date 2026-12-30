# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP, GraphQL, gRPC, and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

Current release: **v0.8.2** · [Download](https://github.com/liwook/WireReq/releases) · [Changelog](CHANGELOG.md)

## Startup speed at a glance

Measured with the same collection imported into all three apps:

| App | Version | Stack | `T_window` P50 | `T_full` P50 / P95 | `wait` P50 |
| --- | --- | --- | --- | --- | --- |
| **WireReq** | 0.5.5 | Go + MyGo (Native UI, no WebView2) | **145.6 ms** | **403.4 / 442.1 ms** | **257.9 ms** |
| Yaak | 2026.9.1 | Tauri + Rust + React (WebView2) | 616.0 ms | 884.8 / 896.3 ms | 268.9 ms |
| ApiArk | 0.4.6 | Tauri v2 (WebView2) | 44.2 ms | 859.5 / 871.4 ms | 815.5 ms |

`T_window` = launch to the first visible window, `T_full` (primary) = launch to the fully displayed main UI, `wait = T_full − T_window`; P50 / P95 are the median / 95th percentile over 10 runs. Test machine: Windows 11 26H2 / Ryzen 5 5600 / 16 GB / WebView2 151. ApiArk shows its window faster but stays blank for ~781 ms; on `T_full`, WireReq is ~2.1× faster. Methodology and reproduction: [docs/benchmark.md](docs/benchmark.md).

## Preview

| HTTP requests                                         | Authentication                                        |
| ----------------------------------------------------- | ----------------------------------------------------- |
| ![WireReq HTTP workspace](docs/screenshots/m2-http.png) | ![Bearer token authentication](docs/screenshots/m2-auth.png) |

| Environment manager                                     | Request history                                   |
| ------------------------------------------------------- | ------------------------------------------------- |
| ![WireReq environment manager](docs/screenshots/m2-env.png) | ![WireReq history](docs/screenshots/m2-history.png) |

WebSocket workspace:

![WireReq WebSocket workspace](docs/screenshots/m3-ws.png)

OpenAPI import dialog:

![WireReq OpenAPI import](docs/screenshots/m4-import.png)

## Features

- **HTTP:** common methods, path/query parameters, headers, JSON/text/form/multipart/binary bodies, Bearer/Basic/API-key auth, cancellation, redirects, cookies, chunked/SSE streaming, and response inspection.
- **GraphQL:** a dedicated entry in the new menu or GraphQL body mode on an HTTP request; separate Query, Variables, and Operation Name editors, reusing HTTP auth, environments, response inspection, history, and import/export.
- **gRPC:** a dedicated workspace with server reflection or local `.proto` files, unary and server/client/bidirectional streaming, Metadata, TLS/skip-verify/CA cert, live responses with Header/Trailer display; CLI `send` is supported too.
- **Responses & previews:** status line, headers, syntax-highlighted text, raw streaming, saved response variants, copy/save body, a 10 MiB truncation limit, binary hex preview; JSON formatting and automatic image preview for PNG/JPEG/GIF/WebP/BMP/SVG.
- **WebSocket:** ws/wss connections with headers and subprotocols, connect/cancel/disconnect, text/JSON and file-backed binary messages, in-memory message stream, close code/reason, and environment interpolation.
- **Environments:** `{{name}}` interpolation, secrets stored in the OS credential store, persisted active environment, and a live resolved-URL preview below the URL bar (secrets masked, one-click copy).
- **Import:** OpenAPI 3.0/3.1 (JSON/YAML) and Postman Collection v2.1 (including auth inheritance, response examples, and collection variables) from local files or URLs, with format detection and drag-and-drop.
- **Workspace:** collections, request tabs, debounced asynchronous local autosave, and the newest 100 history entries reduced to scheme/host/path.
- **Settings:** Simplified Chinese / English UI, light/dark/follow-system themes, background presets, accent colors, 60%–140% font size, density, remembered panel widths; request timeout, redirects, no-cache headers, and close confirmation.
- **Updates:** built on MyGo's official signed updater; Windows silent installs relaunch automatically, other platforms show a manual-start hint; the update dialog renders release notes as native Markdown.
- **Native UI** on Windows, macOS, and Linux.

Not included yet: scripts and assertions, OAuth2 browser flows, `.proto` import, a mock server, cloud sync, and plugins.

## Headless CLI (for AI agents)

With a subcommand, WireReq runs without a GUI and prints single-line JSON, letting an external AI agent call requests you have already configured in the desktop app (no model API key required):

```sh
WireReq.exe list                  # list saved requests
WireReq.exe get <id>              # inspect a request (credentials redacted)
WireReq.exe schema <id>           # variables and credential names it needs
WireReq.exe send <id> --env-var TOKEN=...   # send an HTTP / GraphQL / gRPC request
```

Open **Settings → Tools → Agent integration** to see the executable path and copy or save an agent rule snippet; `WireReq.exe help` returns the full guide.

Common flags: `--data-dir <dir>`, `--env <name>`, `--env-var NAME=VALUE` (repeatable), `--timeout 10s`; `send` supports HTTP, GraphQL, and gRPC (use the GUI for WebSocket), with gRPC flags `--proto <file>`, `--proto-path <dir>`, `--reflection`, and `--plaintext`. The system credential store is never read; secrets come only from explicit `--env-var`. Output is single-line UTF-8 JSON; on Windows PowerShell 5.1 set UTF-8 console output encoding first. See [docs/agent-cli.md](docs/agent-cli.md) for details.

## Development

- Go 1.27.5 or newer; the module declares the toolchain and Go downloads it automatically (`GOTOOLCHAIN=auto`).
- No Node.js or Bun; the MyGo CLI is pinned as a `go.mod` tool, so use `go tool mygo`.

```sh
go tool mygo dev        # develop with live reload
go test ./... -cover    # headless UI tests, unit tests, and coverage
go tool mygo vet .      # Go and MyGo native-UI checks
go tool mygo build      # package the app for this machine
```

CI runs formatting checks, tests with a coverage summary, `go vet`, MyGo vet, and a build on Linux, macOS, and Windows.

To publish a release, make sure the version in `mygo.json` matches the tag, then push the `v*` tag; GitHub Actions packages all three platforms and creates the GitHub Release:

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

WireReq writes warnings and errors to `<UserDataDir>/wirereq.log`, next to `workspace.json`. The log rotates at 1 MB, keeps up to 3 backups, and retains files for 14 days. Logs never contain request/response bodies, header values, tokens, API keys, secret values, or full URLs. If file logging cannot be initialized, WireReq falls back to stderr.

## Contributing

Small fixes and documentation improvements are welcome. For larger changes, please open an issue first.

## License

[MIT](LICENSE)
