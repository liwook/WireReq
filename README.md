# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

> **Status: early development (M1).** The native workspace layout is in place with in-memory sample data. The Send, Connect, and Import controls stay disabled until the HTTP, WebSocket, and OpenAPI milestones; nothing is sent or persisted yet. The first release is planned as v0.1.0.

## Preview

The current M1 layout with sample data:

![WireReq HTTP workspace](docs/screenshots/m1-http.png)

![WireReq WebSocket workspace](docs/screenshots/m1-ws.png)

## Planned for v0.1

- **HTTP:** common methods, path and query parameters, headers, JSON/text/form/multipart/file bodies, Bearer/Basic/API-key auth, cancellation, redirects, cookies, and response inspection.
- **WebSocket:** ws/wss connections, headers, text and binary messages, message history per session, and close information.
- **OpenAPI import:** OpenAPI 3.0 and 3.1 from a local file or URL.
- **Workspace:** collections, request tabs, environments and variables, local autosave, and history without persisting secret values.
- **Native UI** on Windows, macOS, and Linux. The first UI language is Chinese.

Not planned for v0.1: scripts and assertions, OAuth2 browser flows, GraphQL/gRPC, a mock server, cloud sync, and plugins.

## Roadmap

| Milestone | Scope |
| --- | --- |
| M0 | Repository scaffold, toolchain, CI |
| M1 | Native UI layout with in-memory sample data |
| M2 | Working end-to-end HTTP requests |
| M3 | WebSocket sessions |
| M4 | OpenAPI import |
| M5 | History, search, shortcuts, packaging, and the v0.1.0 release |

## Development

Requirements:

- Go 1.27.5 or newer. The module declares the toolchain it needs and Go can download it automatically when `GOTOOLCHAIN=auto` (the default).
- No Node.js or Bun is needed; this is a native UI project.

The MyGo CLI is pinned in `go.mod` as a Go tool. Run it with `go tool mygo`; there is no need to install a global `mygo` binary.

```sh
go tool mygo dev      # develop with live reload
go test ./...         # headless UI and unit tests
go tool mygo vet .    # Go and MyGo native-UI checks
go tool mygo build    # package the app for this machine
```

## Contributing

Small fixes and documentation improvements are welcome. For larger changes, please open an issue first. See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
