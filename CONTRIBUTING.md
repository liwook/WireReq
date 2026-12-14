# Contributing to WireReq

Thanks for taking the time to contribute.

## Before you start

- For anything larger than a small fix or documentation change, please open an issue first so the approach can be agreed on.
- Read the MyGo guidance that ships with the pinned CLI before changing native UI code:

  ```sh
  go tool mygo skills get maintenance
  ```

- Use the Go toolchain declared in `go.mod` and the MyGo CLI pinned there. Do not rely on a global `mygo` installation.

## Development

```sh
go tool mygo dev
go test ./...
go tool mygo vet .
```

For formatting, run `gofmt` on the files you changed.

Native UI tests use `ui.NewTester` and run without opening a window. When a change adds or changes interaction, add or update a test for it. Keep sample data and fixture files free of real credentials or captured private traffic.

## Commits and pull requests

- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages.
- Keep the repository buildable at every commit. Each commit should be a coherent, complete change with its tests and any needed documentation; do not push `WIP` commits to `main`.
- Keep unrelated refactors out of feature commits.
- In a pull request, describe the behavior change, how it was tested, and any known limitations. Mention the platforms you manually verified.

## License

By contributing, you agree that your contributions are licensed under the project's [MIT License](LICENSE).
