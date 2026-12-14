# WireReq

[中文](README.zh-CN.md)

WireReq is a native desktop API client for HTTP and WebSocket, written in Go and built with [MyGo](https://github.com/egoist/mygo). It is meant to start quickly, stay out of the way, and keep request data on the local machine.

> **Status: M2 complete.** HTTP requests work end to end, with environments, authentication, saved response variants, and history. WebSocket connections (M3) and OpenAPI import (M4) are next. The first release is planned as v0.1.0.

## Preview

| HTTP requests | Authentication |
| --- | --- |
| ![WireReq HTTP workspace](docs/screenshots/m2-http.png) | ![API key authentication](docs/screenshots/m2-auth.png) |

| Environment manager | Request history |
| --- | --- |
| ![WireReq environment manager](docs/screenshots/m2-env.png) | ![WireReq history](docs/screenshots/m2-history.png) |

The WebSocket workspace shell, ready for connections in M3:

![WireReq WebSocket workspace](docs/screenshots/m2-ws.png)

## What works in M2

- **HTTP:** common methods, path and query parameters, headers, JSON/text/form/multipart/binary bodies, Bearer/Basic/API-key authentication, cancellation, redirects, cookies, and response inspection.
- **Responses:** status line, headers, syntax-highlighted text bodies, saved response variants, response-body copy and file save, a 10 MiB response limit with truncation notice, and a hexadecimal preview for binary responses.
- **Environments:** variables with `{{name}}` interpolation across requests, secret variables in the operating system credential store, and active-environment persistence.
- **Workspace:** collections, request tabs, local autosave, and request history that keeps the newest 100 records without headers, bodies, authentication material, or resolved secret values.
- **Native UI** on Windows, macOS, and Linux. The first UI language is Chinese.

## Planned next

- **WebSocket:** ws/wss connections, headers, text and binary messages, message history per session, and close information.
- **OpenAPI import:** OpenAPI 3.0 and 3.1 from a local file or URL.

Not planned for v0.1: scripts and assertions, OAuth2 browser flows, GraphQL/gRPC, a mock server, cloud sync, and plugins.

## Roadmap

| Milestone | Scope |
| --- | --- |
| M0 | Repository scaffold, toolchain, CI |
| M1 | Native UI layout with in-memory sample data |
| M2 | Working end-to-end HTTP requests |
| M3 | WebSocket sessions |
| M4 | OpenAPI import |
| M5 | Polish, shortcuts, accessibility, packaging, and the v0.1.0 release |

## Development

Requirements:

- Go 1.27.5 or newer. The module declares the toolchain it needs and Go can download it automatically (`GOTOOLCHAIN=auto` is the default).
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
