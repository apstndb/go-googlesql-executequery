# AGENTS.md

Project-specific guidance for any AI agent collaborating on this
repository. The CLAUDE.md symlink at the root points to this file.

## Language policy

English only. This applies to:

- All code, comments, and documentation in this repository.
- Commit messages.
- GitHub issues and pull requests filed against this repository.

Discussion threads with the user can be in any language; only artefacts
that land in this repo are constrained.

## Build and test

```sh
mise install                    # installs Go and golangci-lint at pinned versions
git submodule update --init     # populates third_party/googlesql
mise run ci                     # lint + test + build
mise run test:corpus            # corpus golden tests (separate from ci)
mise run test:integration       # headless browser tests for --web (chromedp)
```

Do not introduce a `Makefile`, `Taskfile.yml`, or shell scripts that
duplicate `mise.toml`. Add new automation as `mise.toml` tasks.

All dev-tool versions live in `mise.toml`. Pin new tools there.

## Versioning

Releases use `v<go-googlesql-Major.Minor>.<YYYYMMDD>` with date
carry-over on collision. See `RELEASING.md`.

## Submodule policy

`third_party/googlesql/` is a git submodule of `google/googlesql`,
sparse-checked-out to a small subset of upstream files. It exists
because this project is an Apache-2.0 derivative of `execute_query`,
and the submodule supplies:

- the `execute_query.md` user-facing documentation,
- the C++ source we hand-port catalog schemas from
  (`googlesql/testdata/sample_catalog.cc`),
- the TPCH `describe.txt` schema definitions,
- the SQL example corpus used by `test:corpus`,
- the verbatim `ABSL_FLAG(...)` help strings used by the CLI.

Do not modify upstream files in-place. Bump the submodule by updating
its commit pin and re-running `mise run ci`.

## Modes (current)

Supported: `parse`, `unparse`, `analyze` (alias `resolve`).

Unsupported (return `ErrUnsupportedMode`):

- `unanalyze` / `sql_builder` — `go-googlesql` does not export
  `SQLBuilder`. Unblocked when upstream exposes a Resolved → SQL
  function.
- `explain` — `go-googlesql` does not export the reference
  evaluator. Unblocked when upstream ships `PreparedQuery` /
  `PreparedStatement`.
- `execute` — same as `explain`.

When adding new modes, mirror the C++ `ExecuteQuery` dispatcher in
`executequery.go` and add per-mode tests.

## Flag policy

Every C++ `execute_query` flag falls into one of three categories:

- **fully wired** — mapped to `AnalyzerOptions` / `LanguageOptions`,
  CLI-only behaviour (`--web`, `--port`), or another supported code
  path with no `ErrUnsupportedFlag` at validation time;
- **partially wired** — honoured for a subset of upstream behaviour
  only. Keep upstream `--help` verbatim; document the Go-port scope
  in README, `unsupported.go` reason strings (for the still-blocked
  cases), and code comments at the call site. Today:
  `--output_mode=box|json` and `--use_box_glyphs` apply to catalog
  `DESCRIBE` output only (not parse/analyze JSON or execute tables);
- **defined and rejected** when set to a non-default value — returns
  `ErrUnsupportedFlag` from `Config.Validate()` or `Run()`.

Each rejected flag has a Go source-code comment block at its
declaration (in `cmd/execute_query/flags.go` or `unsupported.go`)
documenting:

1. what the flag does in upstream,
2. why it cannot be honoured today (the specific missing API), and
3. what upstream change unblocks it.

The same prose is exposed as the runtime error suffix and as the
`--help` annotation for rejected flags, via a per-flag `ReasonFlag*`
constant.

CLI help text is **verbatim** from the upstream `ABSL_FLAG(...)`
declarations. Do not paraphrase partial-scope limits into `--help`;
document those in README / reason strings instead. When upstream
changes a help string, update the constant and the submodule pin
together.

## Catalogs

Available analyze-only: `none`, `sample`, `tpch`, `tpch_graph`.

`tpch_graph` adds the join pseudo-columns from upstream's
`tpch_catalog.cc` (e.g. `Customer.Orders : MULTIROW<Orders>`). Walking
those pseudo-columns requires
`--enabled_language_features=ALL_MINUS_DEV,+FEATURE_ROW_TYPE` (the
`--catalog` help text says so). The
`Column::JoinColumnAttributes` upstream attaches to each pseudo-column
is **not** set — `go-googlesql.OptionalJoinColumnAttributes` has no exported
constructor or `SimpleColumn` setter — so behaviour that relies on
those attributes (e.g. upstream's join-flattening rewrite) will
diverge.

Adding a catalog ⇒ hand-port the schema into `catalog/` (no row
data needed; data is unused without an evaluator). Add a unit test
asserting each registered table resolves through `analyze`.

For catalogs that need types beyond the scalar `TypeKind` set —
proto messages, enums, structs — register them through the
`PostBuild` hook on `buildSimple`. The hook receives the freshly
constructed `*SimpleCatalog`, the `*Schema` (mutate it to mirror
extra tables into DESCRIBE output), the per-table `SimpleTable`
handle map, and the `*TypeFactory`. From the hook you can:
`SetDescriptorPool` to attach a `*googlesql.DescriptorPool` populated
via `NewFileDescriptorProto.ParseFromString` + `BuildFile`; resolve
`*Descriptor`/`*EnumDescriptor` via `FindMessageTypeByName`/
`FindEnumTypeByName`; build types via `TypeFactory.MakeProtoType`/
`MakeEnumType`/`MakeStructType`; and `AddOwnedTable` directly for
tables that don't fit the Schema → buildTable flow.
`catalog/sample_proto.go` is the reference implementation —
hand-builds a minimal `descriptorpb.FileDescriptorProto` (no protoc
dep), so `google.golang.org/protobuf` is the only Go-side dependency
this path adds.

## Cache directory

Always resolve through `cache.Default()` or honour `--cache_dir`.
Never write under `/tmp` or the current working directory.

The cache subdir is keyed by the linked `go-googlesql` module
version (read from `runtime/debug.ReadBuildInfo`). With go-googlesql
v0.2.3+ (wasm2go), `googlesql.Init()` takes no arguments and there
is no wazero compilation cache — `cache.Setup` only ensures the
directory exists and calls `Init`. `--cache_dir`, `--no_cache`, and
`--compilation_mode` remain as backward-compatible no-ops.

## Investigation dependencies

Clone exploratory clones into `.tmp/` (gitignored). Do not commit
them. The submodule under `third_party/googlesql` is the only
pinned-by-this-repo dependency.

## Workaround comment convention

`go-googlesql` is a binding to upstream `google/googlesql` (C++).
Whenever code works around a missing or buggy `go-googlesql` API
the comment at the workaround site must:

1. **Cite the upstream C++ symbol** that ought to be exposed (so the
   "natural code" claim is verifiable, not speculative).
2. **Show the natural Go code** that would call the bound form of
   that symbol.
3. **Spell out what we do instead** and the upstream change that
   unblocks deletion of the workaround.

Verify the upstream symbol against the pinned submodule before
writing the comment:

```sh
cd third_party/googlesql && git cat-file -p HEAD:googlesql/<path>.h | grep -nE '<symbol>'
```

If upstream itself has no equivalent API, that's not a binding gap —
write the comment as an implementation note, not a workaround.

Use this shape:

```go
// Workaround [go-googlesql v0.2.3]: <one-line bug summary>.
//
// Upstream C++ API: <fully-qualified C++ symbol(s)>
//   (see third_party/googlesql/<path>.h).
//
// Natural Go code:
//   <2-3 lines of the obvious bound call we would make>
//
// Instead, <what this code does and why> Unblocked when go-googlesql
// exposes <Go binding shape>.
```

The error / `--help` strings under `unsupported.go` follow a
parallel "what / why / unblocked when" shape; reuse the same
phrasing so users and code readers see consistent reasoning.

## go-googlesql gotchas

Quirks of `go-googlesql` v0.2.3 that are not obvious from the
public API and have already cost real debugging time:

- `ParserOptions.SetLanguageOptions(lo)` *moves-from* its argument on
  the wasm side. The caller's `*LanguageOptions` survives as a Go
  handle but now points at a default-constructed instance with no
  enabled features. Hand the parser its own freshly-built copy
  (`executequery.go` builds a separate `parserLO` exactly for this);
  never share one `*LanguageOptions` between `ParserOptions` and
  `AnalyzerOptions`.
- `SimpleCatalog.AddOwnedTable(table)` calls `clearPtrAny(table)` after
  the wasm trip, so any retained `*SimpleTable` handle becomes null.
  If you need to mutate tables after they are part of a catalog,
  populate them *before* calling `AddOwnedTable` (see the `postBuild`
  hook on `catalog.buildSimple`), or switch to `AddTable` and own the
  table from Go.
- `go-googlesql.OptionalJoinColumnAttributes` is exported but has no
  constructor or `SimpleColumn` setter. There is currently no way to
  attach `Column::JoinColumnAttributes` from Go.
