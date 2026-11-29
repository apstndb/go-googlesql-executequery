# go-googlesql-executequery

A Go-native port of upstream
[`google/googlesql`](https://github.com/google/googlesql)'s
[`execute_query`](https://github.com/google/googlesql/blob/master/execute_query.md)
tool, built on top of
[`go-googlesql`](https://github.com/goccy/go-googlesql) (pure-Go
GoogleSQL bindings via wasm2go — no cgo).

This repository ships:

- `execute_query` — a CLI binary that mirrors the upstream flag surface.
- `executequery` — an exported Go package usable as a library.
- `executequery/cache` — a small helper that resolves a safe,
  per-user, per-`go-googlesql`-version cache directory.

## Status

`go-googlesql` only exposes parser and analyzer functionality;
its compiled `googlesql.wasm` does not yet ship a reference evaluator
or a Resolved-AST → SQL builder. As a result this port supports three
of the upstream tool's six modes today:

| Mode        | Status        |
|-------------|---------------|
| `parse`     | supported     |
| `unparse`   | supported     |
| `analyze`   | supported     |
| `unanalyze` | not supported (no `SQLBuilder` exposed by `go-googlesql`) |
| `explain`   | not supported (no reference evaluator exposed by `go-googlesql`) |
| `execute`   | not supported (no reference evaluator exposed by `go-googlesql`) |

Every upstream `execute_query` flag is recognised by the CLI. Flags
that depend on unsupported modes (execute, explain, unanalyze, and
evaluator-only options) return a structured error rather than
`flag provided but not defined`. A few flags are **partially wired**
today — they affect catalog `DESCRIBE` output only, not parse/analyze
or execute result tables:

| Flag | Scope in this port |
|------|--------------------|
| `--output_mode=box\|json` | `DESCRIBE` only (`json` for other statements is rejected) |
| `--use_box_glyphs` | `DESCRIBE` box drawing (Unicode default; `false` → ASCII) |

Catalog-backed `DESCRIBE` works with `--catalog=sample`, `tpch`, or
`tpch_graph` (the latter needs
`--enabled_language_features=ALL_MINUS_DEV,+FEATURE_ROW_TYPE`).

The `--web` flag runs an HTTP UI on the IPv4 loopback address
`127.0.0.1` (`--port` defaults to `8080`).
Parse, unparse, and analyze are available in the browser; execute and
explain remain unsupported in both CLI and web UI.

Unsupported flags carry a comment (and `--help` suffix) explaining what
they do upstream, why they cannot be honoured today, and what change
unblocks them. See `unsupported.go` and `AGENTS.md`.

## Versioning

Releases use `v<go-googlesql-Major.Minor>.<YYYYMMDD>`, with date
carry-over on collision. See `RELEASING.md`.

## Quick start

```sh
mise install                       # installs Go and golangci-lint
git submodule update --init        # populates third_party/googlesql
mise run build                     # produces bin/execute_query

bin/execute_query --mode=parse 'SELECT 1+1'
bin/execute_query --mode=analyze --catalog=tpch 'SELECT count(*) FROM Orders'
bin/execute_query --catalog=tpch 'DESCRIBE Orders'
bin/execute_query --web --port=8080   # local UI at http://127.0.0.1:8080
```

`mise run ci` runs lint, tests, and build.

## Library

```go
import (
    "context"
    "os"

    "github.com/apstndb/go-googlesql-executequery"
    "github.com/apstndb/go-googlesql-executequery/cache"
)

func main() {
    if err := cache.Setup(); err != nil {
        panic(err)
    }
    cfg := executequery.Config{Modes: []executequery.Mode{executequery.ModeAnalyze}}
    if err := executequery.Run(context.Background(), "SELECT 1+1",
        cfg, executequery.NewTextWriter(os.Stdout)); err != nil {
        panic(err)
    }
}
```

## License

Apache-2.0. See `LICENSE` and `NOTICE`. This is a derivative work of
`google/googlesql` (Apache-2.0); upstream files referenced under
`third_party/googlesql/` are imported via a git submodule pinned to a
specific commit.
