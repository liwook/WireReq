# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

> **Status: M4 complete, with HTTP response enhancements.** HTTP, WebSocket, and OpenAPI / Postman import work end to end, with environments, authentication, saved response variants, and history. HTTP responses now stream raw chunks, format JSON on demand, and preview images with a Hex fallback. Milestone M5 (polish and packaging) is next. The first release is planned as v0.1.0.

## Preview


| HTTP requests                                           | Authentication                                          |
| ------------------------------------------------------- | ------------------------------------------------------- |
| ![WireReq HTTP workspace](docs/screenshots/m2-http.png) | ![API key authentication](docs/screenshots/m2-auth.png) |


| Environment manager                                         | Request history                                     |
| ----------------------------------------------------------- | --------------------------------------------------- |
| ![WireReq environment manager](docs/screenshots/m2-env.png) | ![WireReq history](docs/screenshots/m2-history.png) |

The WebSocket workspace with a connected session:

![WireReq WebSocket workspace](docs/screenshots/m3-ws.png)

The OpenAPI import dialog:

![WireReq OpenAPI import](docs/screenshots/m4-import.png)

## What works

- **HTTP:** common methods, path and query parameters, headers, JSON/text/form/multipart/binary bodies, Bearer/Basic/API-key authentication, cancellation, redirects, cookies, raw streaming for chunked/SSE responses, and response inspection.
- **Responses:** status line, headers, syntax-highlighted text bodies, raw streaming display, saved response variants, response-body copy and file save, a 10 MiB response limit with truncation notice, and a hexadecimal preview for binary responses.
- **Response previews:** JSON formatting toggle, automatic image previews for PNG/JPEG/GIF/WebP/BMP/SVG, and a Hex fallback when an image cannot be decoded.
- **WebSocket:** ws/wss connections with headers and comma-separated subprotocols, connect/cancel/disconnect, text/JSON and file-backed binary messages, an in-memory message stream per session, close code and reason, and environment interpolation.
- **Environments:** variables with `{{name}}` interpolation across requests, secret variables in the operating system credential store, and active-environment persistence.
- **OpenAPI import:** OpenAPI 3.0 and 3.1 JSON or YAML from a local file or HTTP(S) URL; each operation becomes an HTTP request with server-prefixed URLs, path/query/header parameters, and JSON request-body examples.
- **Postman import:** Postman Collection v2.1 JSON from a local file or HTTP(S) URL, with automatic format detection and drag-and-drop. Folders, requests, query parameters, headers, body modes, auth inheritance, response examples, and collection variables are imported; variables create an environment, while scripts and unsupported fields are skipped with warnings.
- **Workspace:** collections, request tabs, local autosave, and request history that keeps the newest 100 records with URLs reduced to scheme/host/path and without headers, bodies, authentication material, or resolved secret values.
- **Native UI** on Windows, macOS, and Linux. The first UI language is Chinese.

## Planned next

- **M5:** polish, shortcuts, accessibility, packaging, and the first v0.1.0 release.

Not planned for v0.1: scripts and assertions, OAuth2 browser flows, GraphQL/gRPC, a mock server, cloud sync, and plugins.

## Roadmap


| Milestone | Scope                                                               |
| --------- | ------------------------------------------------------------------- |
| M0        | Repository scaffold, toolchain, CI                                  |
| M1        | Native UI layout with in-memory sample data                         |
| M2        | Working end-to-end HTTP requests                                    |
| M3        | WebSocket sessions                                                  |
| M4        | API document import (OpenAPI, Postman)                              |
| M5        | Polish, shortcuts, accessibility, packaging, and the v0.1.0 release |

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
