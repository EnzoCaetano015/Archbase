# Contributing to Archbase

Install Git and Go 1.26 or newer, then run:

```sh
git clone https://github.com/EnzoCaetano015/Archbase.git
cd Archbase
go build -trimpath ./cmd/arc
go test ./...
go vet ./...
```

Try `./arc help` (`.\arc.exe help` on Windows). Run `arc` without arguments
in a terminal to try the TUI. Node.js 24+ is needed for the
[documentation portal](site/README.md) and Cursor plugin tests.

Before opening a pull request, format changed Go files with `gofmt -w` and
run the relevant tests. To run a focused check, use a package path, for example
`go test ./internal/cli ./internal/mcp`. The end-to-end suite also exercises
local Git fixtures and may take several minutes.

See [development](docs/development.md) for the package map, CI checks and
provider extension guide. Follow [AGENTS.md](AGENTS.md) for project boundaries
and compatibility requirements. In your pull request, describe the problem,
the change, and how you verified it. When changing a public contract, update
its schema, tests and documentation together.
