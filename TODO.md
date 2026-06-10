# TODO

Living checklist for follow-up work. Keep entries terse; move detail
into `unsupported.go` reason constants or commit messages.

## Release / housekeeping (post-implementation)

- [x] Rename working directory → `go-googlesql-executequery` (already
      done on disk; this entry was stale).
- [x] Initial commit and push.
      Confirm there are no embedded secrets or stray cache directories
      first (`.tmp/` is gitignored; double-check `git status`).
- [x] Create the GitHub repo at `apstndb/go-googlesql-executequery` and
      push `main` plus the initial release tag.
- [x] Cut the first release: `v0.2.YYYYMMDD` (go-googlesql v0.2.x line).
      See `RELEASING.md` for the carry-over rule. (Shipped `v0.2.20260509`.)
- [x] Confirmed macOS CI leg exercises `cache.Default()`:
      `cache.TestDefaultUnderUserCacheDir` sets `HOME` to a temp dir
      and asserts the resolved path lands under it, which on macOS
      goes through `~/Library/Caches/...`. Run as part of `mise run
      ci` on the `macos-latest` matrix entry.

## Documentation polish

- [ ] Replace each "(tracked at: TBD upstream issue once filed)" in
      `unsupported.go` with a real link, after filing the issues
      against `go-googlesql`.
- [x] Flesh out `RELEASING.md` with concrete CI-verification steps
      (which workflow to watch, how to retry on flake, etc.).
- [x] Add a usage example block to `cmd/execute_query/main.go`'s
      `usage` string (the upstream `kUsage` only shows the bare
      shape; readers benefit from a `--mode=parse "SELECT 1"` example).
- [x] Extend `usage` with the `--web [--port=<port>]` invocation shape
      (upstream `execute_query.cc` `kUsage`).

## Consistency and docs (post DESCRIBE / box / web review)

Partially supported flags (`--use_box_glyphs`, `--output_mode`) affect
**DESCRIBE catalog output only** today; upstream help text still mentions
resolved AST and execute result tables verbatim.

- [x] README: document supported modes, DESCRIBE, `--web`, and
      partially wired flags (not "every non-default flag errors").
- [x] AGENTS.md flag policy: add a third category — **partially wired**
      (DESCRIBE-only today for `--output_mode` and `--use_box_glyphs`).
- [x] `cmd/execute_query/flags.go` file header: stop claiming every
      unsupported flag carries `(NOT SUPPORTED ...)`.
- [x] `unsupported.go`: tighten `ReasonFlagOutputMode*` strings to say
      box/json are DESCRIBE-only; textproto/json-for-analyze still blocked.
- [x] `cmd/execute_query/register.go`: move `output_mode` out of the
      "Unsupported sinks" comment block; group supported partial flags.
- [x] `defaultWebPort` constant (8080) shared by CLI and docs comments.
- [x] DESCRIBE missing object: match upstream `INVALID_ARGUMENT` error
      instead of boxed "Object not found" success output.
- [x] Web UI: wire `UseBoxGlyphs` / `OutputMode` from form (or document
      CLI-only).
- [x] `writer.go`: fix `Described` comment (DESCRIBE-only, not execute).
- [x] `--port` without `--web`: warn or reject (upstream ignores silently).
- [x] Tests: DESCRIBE not-found parity; `--output_mode=box` on analyze
      (document no-op or reject); optional upstream golden for `DESCRIBE Orders`.
- [ ] Optional: corpus golden for full upstream `DESCRIBE Orders` box output.

## v0.2+ feature unlocks (gated on upstream)

Each item below is recognised today as a flag/value and rejected with
a structured `ErrUnsupportedFlag` / `ErrUnsupportedMode` /
`ErrUnsupportedCatalog`. The reason strings in `unsupported.go`
spell out the precise upstream change that unblocks each one.

- [ ] `--mode=unanalyze` / `sql_builder` and `--target_syntax`.
      Needs a Resolved-AST → SQL builder exposed by go-googlesql
      (upstream's `SQLBuilder`).
- [ ] `--mode=execute` and `--mode=explain`.
      Needs the reference evaluator (`PreparedQuery`,
      `PreparedStatement`, or equivalent) exposed by go-googlesql.
      Unblocks execute-mode `--output_mode=box`, full `--use_box_glyphs`
      (resolved AST + result tables), `--evaluator_*`, and
      `--max_statements_to_execute`. DESCRIBE-only box/json/glyphs are
      already wired (see "Consistency and docs" above).
- [ ] `--output_mode=textproto` / `json` for parse and analyze modes.
      Needs `Serialize(*Proto)` on AST and Resolved node types in
      go-googlesql, or a hand-rolled visitor (significant work).
- [ ] `--descriptor_pool=generated`.
      Needs wasm-boundary descriptor-pool plumbing in go-googlesql so
      the host's `protoreflect.GlobalTypes` (or an equivalent
      registry) can be made available to the analyzer.
- [ ] `--import_path` (IMPORT MODULE).
      Needs `ModuleFactory` exposed by go-googlesql.
- [x] `--use_box_glyphs` for DESCRIBE box output (Unicode default;
      `false` → ASCII `+`/`-`/`|` like upstream `kAsciiBoxGlyphs`).
- [x] `--web` and `--port`.
      Basic HTTP UI shipped. Uses a hand-written `html/template` page
      (not the upstream CivetWeb/C++ templates) with a form for SQL,
      mode checkboxes, and catalog selection. Results are rendered as
      styled HTML via `internal/webui.HTMLWriter`.
      
      Known gaps / follow-up:
      - [x] Headless-browser integration tests (`mise run test:integration`,
            chromedp): POST `/run` as `application/x-www-form-urlencoded`
            (matching default HTML form encoding), assert Parse/Analyze HTML.
      - [ ] The `handleRun` endpoint returns raw HTML fragments; the
            JavaScript `fetch` replaces `result.innerHTML`. This works
            but is not a polished SPA. Consider htmx or a proper JSON
            API + client-side rendering if the UI grows.
      - [ ] Upstream's web UI supports checkbox toggles for each mode
            and a dropdown for catalog; parity is close but not exact.
      - [ ] No syntax highlighting in the SQL textarea (upstream uses
            highlight.js in the page template).
      - [x] Advanced form wires `--output_mode` and `--use_box_glyphs`
            for DESCRIBE (partial flag parity with CLI).
- [ ] `DEFINE MACRO` / macro expansion.
      Needs `MacroCatalog` register/lookup methods plus
      `ParserOptions.SetMacroCatalog`. The `MacroCatalog` type is
      already a placeholder in go-googlesql but has no mutator API.
- [x] `--catalog=tpch_graph` is supported. `catalog/tpch_graph.go`
      ports `AddJoinColumns`/`AddJoinColumn`/`AddOneJoinColumn` from
      upstream `tpch_catalog.cc:331-468`, using
      `TypeFactory.MakeRowType3` and `NewSimpleColumn(…,
      isPseudoColumn=true, isWritableColumn=false)`. Analyze and
      DESCRIBE both work; pseudo-col traversal (`SELECT c.C_NAME FROM
      Customer c, c.Orders o`) resolves correctly when the user
      passes `--enabled_language_features=ALL_MINUS_DEV,+FEATURE_ROW_TYPE`
      (mirrors upstream's requirement, called out in `--help`).

      Found and fixed a go-googlesql v0.2.1 footgun while wiring this:
      `ParserOptions.SetLanguageOptions` *moves-from* its argument on
      the wasm side, leaving the caller's `*LanguageOptions` handle
      pointing at a default-constructed instance with no features
      enabled. `executequery.go:55-61` now builds a dedicated
      `parserLO` so the analyzer's LO survives unchanged. File this
      upstream against `go-googlesql` so the move-from semantics
      are documented (or fixed to copy).

      Known residual gap: `OptionalJoinColumnAttributes` is exported
      by go-googlesql v0.2.1 but with no constructor or `SimpleColumn`
      setter, so we cannot attach the upstream
      `Column::JoinColumnAttributes`. Pseudo-col walks resolve via the
      RowType, but anything that depends on JoinColumnAttributes (e.g.
      upstream's join-flattening rewrite, evaluator-side multi-row
      expansion) will diverge from upstream behaviour.

## Catalog completeness (pure Go-side work)

- [~] Proto / enum / struct sample tables — design complete and a
      demo subset shipped. `catalog/sample_proto.go` hand-builds a
      `descriptorpb.FileDescriptorProto` for `zetasql_test`
      (`TestEnum` + `KitchenSinkPB` with `int64_val` / `string_val` /
      `test_enum`), wires it through `go-googlesql.NewDescriptorPool` →
      `BuildFile` → `FindMessageTypeByName` /
      `FindEnumTypeByName` → `TypeFactory.MakeProtoType` /
      `MakeEnumType`, then registers `TestTable` and `EnumTable` with
      proto- and enum-typed columns. DESCRIBE prints
      `PROTO<…>` / `ENUM<…>` labels; analyze of `KitchenSink.int64_val`
      resolves through `GetProtoField`. The remaining upstream tables
      (`ZZZ_AmbiguousHasTestTable`, `Proto3Table`, `MapFieldTable`,
      `CivilTimeTestTable`, `FieldFormatsTable`, etc.) are not yet
      ported — bringing them in needs the corresponding upstream
      `*.proto` definitions, which would expand the
      `third_party/googlesql` sparse checkout. Track as follow-up.
- [x] Primary keys: `TableSchema` now carries `PrimaryKey []string`,
      `buildTable` calls `SimpleTable.SetPrimaryKey`, and
      `Format()` prints `Primary key: (...)`. tpch_schema and the
      keyed sample tables (`KeyValueWithPrimaryKey`, `TwoIntegers`,
      `FourIntegers`) populate it. Per-column nullability is not yet
      surfaced — `NewSimpleColumn` has no nullable bool; would need
      `NewSimpleColumn2(*AnnotatedType, …)` plus an `AnnotatedType`
      builder. Defer until needed.

## Tooling

- [x] Wire `mise run fmt` through `golangci-lint fmt` (formatters from
      `.golangci.yml`, currently **gofumpt** with `module-path` /
      `extra-rules`).
- [x] Pin `golangci-lint` to a specific minor version in `mise.toml`
      (currently `"2"`); avoid surprises from major upgrades.
- [x] Consider an `actions/cache@v4` step in CI for the wazero
      compilation cache directory, to amortise the ~3 s wasm
      compile across runs. (Removed with wasm2go switch — no
      compilation cache exists.)

## Protobuf Code Generation (protoc-gen-go)

- [x] Update `third_party/googlesql` sparse-checkout to include `googlesql/public/options.proto` (and any required dependencies like `type.proto` or `testdata/*.proto`).
- [x] Add `protoc` and `protoc-gen-go` to `mise.toml` as dependencies, and define a `mise run generate` task to compile the protos.
- [x] Eliminate custom option workarounds (`ideally_enabled`, `in_development`) by reading proto extensions via `protoreflect` and name-based matching to compute `DEFAULTS_MINUS_DEV` and `ALL_MINUS_DEV` correctly.
- [ ] Refactor `catalog/sample_proto.go` to use the generated `FileDescriptorProto` from compiled test protos instead of hand-building it.

### Wasm enum value offset (discovery)

go-googlesql v0.2.3+ (wasm2go via `goccy/googlesqlwasm2go` v0.1.0) assigns
**different numeric values** to `LanguageFeature` and
`ResolvedASTRewrite` enum members than the committed
`googlesql/public/options.proto` — even though both derive from the
same `google/googlesql` commit (`36dd14aa`).

Observed pattern: a systematic +1 offset for enum values in
`LanguageFeature` (starting around 14117+) and `ResolvedASTRewrite`
(all values). This is likely an artefact of how wasmify's
`gen-proto` / C++ header parsing generates the Go enum constants
(e.g. skipping or renumbering the proto's 0-value sentinel).

Consequence: **proto enum int values cannot be cast directly to
`googlesql.LanguageFeature` / `googlesql.ResolvedASTRewrite`**.
`zz_enums.go` (and `hack/gen-enums.sh`) remain necessary for
enum iteration and name→value mapping. The proto is used only for
annotation lookup (`in_development`, `ideally_enabled`,
`default_enabled`) via **name-based matching**, which is
version-skew tolerant.

Confirmed: `wasmify`'s `internal/protogen/proto.go` (in `writeEnum`)
explicitly adds a +1 offset to all enum values from the C++ spec
and injects an `_UNSPECIFIED = 0` member to satisfy Protobuf
requirements. This shift occurs regardless of whether the source
C++ enum already has a 0-value.
