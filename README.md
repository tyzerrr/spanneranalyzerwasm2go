# spanneranalyzerwasm2go

**Generated code. Do not edit by hand.**

This repository holds the pure-Go form of the DDL-validation part of the
[Cloud Spanner Emulator](https://github.com/GoogleCloudPlatform/cloud-spanner-emulator).
The emulator's C++ is built for `wasm32-wasip1` with
[wasmify](https://github.com/goccy/wasmify), then the wasm binary is compiled
ahead-of-time into Go source (plus Go assembly) with
[wasm2go](https://github.com/goccy/wasm2go). No cgo, no C toolchain, and no
wasm runtime are needed at build or run time — it is a Go package like any
other. The API entry point lives in
[go-spanner-analyzer](https://github.com/tyzerrr/go-spanner-analyzer); this
repository only carries the generated body.

This follows the same pattern as
[goccy/googlesqlwasm2go](https://github.com/goccy/googlesqlwasm2go), which
compiles Google's GoogleSQL (formerly ZetaSQL) engine to wasm and then to
pure Go the same way. That project covers query analysis for BigQuery/
GoogleSQL; this one covers DDL parsing and semantic validation for Spanner,
built from the emulator instead.

## Provenance

| Source | Version |
|---|---|
| cloud-spanner-emulator | `fc811a1` (patched to drop the PostgreSQL dialect, gRPC, and google-cloud-cpp, to end two checks that never returned, to look up schema nodes in hash sets, and to keep schemas between checks — see `patches/` in go-spanner-analyzer) |
| ICU | 76.1 (data trimmed to case folding, basic normalization, and the root collation only — see `tools/icu-keep.txt`) |
| go-spanner-analyzer (generation config) | v0.4.1 |
| wasmify | v0.8.0 (`7578e43`), which brings wasm2go v0.9.1; run with the step budget on (`WASM2GO_STEP_BUDGET=1`) |
| wasm input | 17.4 MB → this Go output |

The generation pipeline (wasmify config, patches, ICU build, wasm2go
invocation) lives in go-spanner-analyzer's `Makefile` and `tools/`. This
repository is the pipeline's output, published on its own so consumers don't
need Bazel, wasmify, or wasm2go to `go get` the result.

### What v0.4.1 changes

The error handling of GoogleSQL (`googlesql/common/errors.cc`) is linked.
In v0.2.0 to v0.4.0 it was missing, because the build wrote it and the
emulator's `common/errors.cc` to one object file, and its 8 functions were
imports that do nothing. The emulator's sources are the same as in v0.4.0.

| Input | v0.4.0 | v0.4.1 |
|---|---|---|
| Some function calls with the wrong arguments, in a query, a view or a check constraint. `SELECT MAX(Tags, 1) FROM T` on an array column, `SELECT ARRAY_CONCAT([Name], @p) FROM T` | a trap: memory access out of bounds | the emulator's error, `MAX is not defined for arguments of type ARRAY<STRING>` |
| A correct `CREATE FUNCTION`, `AddOne(x INT64) RETURNS INT64 AS (x + 1)` | `Status accessed after move.`, and for a remote function an error with no message | accepted |
| An unknown named argument to `GENERATE_DATE_ARRAY`, `ARRAY_IS_DISTINCT`, `ARRAY_CONCAT_AGG` or `ARRAY_CONCAT` | `No matching signature …` with the signatures | the message of that function |

Of 2,835 recorded checks these 27 answers change and no other. The steps
of a check differ by 0.23% at most. The module imports 37 functions of
`env` where it imported 45, and go-spanner-analyzer's build now fails when
that list changes.

### What v0.4.0 changes

The engine keeps the schema that the DDL of a check built, and goes on from
it when a later check starts with the same statements. It also does less for
each check that reuses nothing, and no longer keeps the schema after every
statement, which made memory grow with the statements. The answers are the
same, with one addition: a DDL error says which statement it is in
(`statement_index`, from 0; before, it was -1).

Measured on one core of an Apple M-series processor, reusing nothing:

| Check | v0.3.1 | v0.4.0 |
|---|---|---|
| A small query | 0.6 million steps | 0.04 million steps |
| `ValidateDDL`: 50 tables of 5 columns, 1 index each | 18 million steps, 0.15 s | 13 million steps, 0.1 s |
| `ValidateDDL`: 62 tables of 32 columns, 3 indexes each | 0.33 billion steps, 2.2 s | 0.21 billion steps, 1.5 s |
| `ValidateDDL`: 62 tables of 102 columns, 3 indexes each | 0.91 billion steps, 4.5 s | 0.56 billion steps, 3.8 s |
| `ValidateDDL`: 62 tables of 302 columns, 3 indexes each | 2.6 billion steps, 13 s | 1.6 billion steps, 10 s |
| `ValidateDDL`: 250 tables of 32 columns, no index | 0.65 billion steps, 3.2 s | 0.40 billion steps, 2.5 s |
| `ValidateDDL`: 100 tables of 1,002 columns, most memory in use | 1.7 GB | 135 MB |
| `ValidateDDL`: 200 tables of 1,002 columns, most memory in use | out of memory (4 GB) | 220 MB |

With a schema to reuse, a query on 50 small tables takes 0.16 million steps
where it took 13 million, and DDL that was validated before about a hundred.

The new export `SetSchemaCacheLimit` sets how many schemas are kept: 0 keeps
none, and a negative number goes back to the default of 256. Use
`Checker.SchemaCacheLimit` of go-spanner-analyzer and not the export.

- `0002-add-facade.patch`: keeps the schemas, with the statements that built
  them, and the types and built-in functions of the instance.
- `0005-reduce-per-node-validation-work.patch`: less work for every node of
  the schema, for every statement.
- `0006-reuse-google-sql-functions.patch`: builds the built-in functions
  once. That was most of the work of a small query.
- `0007-resume-ddl-validation.patch`: validates DDL from a schema that is
  kept, says which statement failed, and lets the schemas in between go.

### What v0.3.1 changes

`ValidateDDL` and `AnalyzeQuery` take far less work on a large schema. The
answers are the same.

For every DDL statement the emulator copies the whole schema, and for every
node it copied it searched the list of all nodes from the start. That lookup
is now a hash set (`0004-look-up-node-kinds-in-hash-sets.patch`). Measured on
one core of an Apple M-series processor:

| `ValidateDDL` | v0.3.0 | v0.3.1 |
|---|---|---|
| 50 tables of 5 columns, 1 index each | 82 million steps, 0.21 s | 18 million steps, 0.15 s |
| 62 tables of 32 columns, 3 indexes each | 6.9 billion steps, 9.3 s | 0.33 billion steps, 2.2 s |
| 62 tables of 102 columns, 3 indexes each | 46 billion steps, 46 s | 0.91 billion steps, 4.5 s |
| 62 tables of 302 columns, 3 indexes each | 352 billion steps, 4 min 44 s | 2.6 billion steps, 13 s |
| 250 tables of 32 columns, no index | 27 billion steps, 29 s | 0.65 billion steps, 3.2 s |

A small query takes what it took: 0.6 million steps, 6 ms.

The steps that are left are heavier: v0.3.1 runs 0.13 to 0.21 billion of them
per second on that core, where v0.3.0 ran 0.4 to 1.2 billion. A step limit
chosen for v0.3.0 is far too generous now.

### What v0.3.0 changes

- `AnalyzeQuery` without any DDL no longer spins on a query that names an
  unknown type. The query is now analyzed against an empty schema
  (`0002-add-facade.patch`).
- `ValidateDDL` no longer spins on a row deletion policy when the foreign
  keys of the descendant tables form a cycle. The check now visits each table
  once (`0003-end-row-deletion-policy-check-on-cycles.patch`).
- A running call can be stopped, see below. Counting the steps has a cost:
  v0.2.0, which does not count them, takes about three quarters of the time
  for the same validation.

## Stopping a call

The generated code counts its steps: the loops and calls it runs. The same
calls with the same inputs take the same number of steps. `base/steps.go` has
the methods of `*base.Module` that use the count:

| Method | What it does |
|---|---|
| `Interrupt()` | Stops the running code within 65,536 steps, with a panic of `base.ErrInterrupted`. May be called from any goroutine. One request causes one stop; code run after it runs on |
| `SetStepLimit(n)` | Stops the code with a panic of `base.ErrStepLimit` when it would go beyond `n` more steps; 0 removes the limit. Call it only when no code of the instance runs, or from a host function the code called |
| `Steps()` | The number of steps taken so far. Exact under the same condition |

Do not call these directly. Use `Checker` in go-spanner-analyzer: a
`context.Context` stops a check, and `StepLimit` bounds its work. A stopped
call leaves the instance in an unknown state, and `Checker` replaces the
instance before it returns.

## Layout

```
data.bin           wasm linear-memory initializer (embedded)
alias.go           cross-package function aliases (go:linkname)
wasm2go.go         module constructor, memory setup
base/              runtime support shared by every part (imports, memory, WASI, step count)
p0/ .. p11/        the converted code, split into 12 parts
```

`base`, `p0`–`p11`, and the repository root are each a **separate Go module**,
not just separate packages. A single Go module is capped at 500 MiB of
source (`module source tree too large`), and the converted output here is
about 600 MB. Splitting it was the only way to publish it as one `go get`-able
unit. Dependencies run one direction only — `p0`..`p11` depend on `base`,
each of `p1`..`p11` also on the part before it, and the root on `base` and
`p11` — so there is no cycle to worry about when one part imports a symbol
defined in another (`alias.go` re-exports those via `go:linkname`).

Each converted part carries three implementations of the same functions,
selected by Go's own build tags — nothing project-specific:

| File | Build constraint | Used when |
|---|---|---|
| `arm64.s` / `decls_arm64.go` | `arm64` | arm64 |
| `amd64.s` / `decls_amd64.go` | `amd64` | amd64, at every `GOAMD64` level |
| `*_pure.go` / `*_pure_1.go` | `!arm64 && !amd64` | other CPUs |

`decls.go` (`amd64 || arm64`) holds what the two assembly versions share. Not
every part has a `*_pure_1.go`. Up to v0.2.0 the amd64 assembly needed
`GOAMD64=v2`; a default amd64 build used the portable Go.

wasm2go emits hand-tuned Go assembly where it can, because it runs several
times faster than the equivalent portable Go. The `_pure` files are the
fallback for architectures without a hand-tuned path.

## An upstream wasm2go bug found while building this

Early arm64 builds produced corrupted assembly: stray text like
`github.com/tyzerrr/go-spanner-N(RSP)` appeared inside `p0/arm64.s`, tens of
thousands of lines of it, while `amd64.s` stayed clean. The first hypothesis —
that placing the generated code under a Go module's own path triggered it —
turned out to be wrong. Isolating the variable with a small throwaway project
(four combinations: import path inside vs. outside a module, with vs.
without a hyphen) showed the real trigger is a **hyphen in the wasm2go
output's import path**; nesting under a module is unrelated. That is why this
package's import path is `spanneranalyzerwasm2go`, not
`go-spanner-analyzer-wasm2go` or similar. We intend to report this to
[goccy/wasm2go](https://github.com/goccy/wasm2go) with the repro.

## Regenerating

This repository is not meant to be edited directly. To reproduce or update
it, work in go-spanner-analyzer, with the patches applied to the emulator and
ICU built (`tools/build_icu_wasm.sh`):

1. Build the wasm in Docker: `make classify STAGE=full`, `make build`,
   `make headers`, `make bridge STAGE=full proto wasm`. After a change to the
   C++ source, run `make wasm-invalidate FILES=...` before `make wasm`: its
   cache does not look at the content of the sources.
2. Generate the Go code on the host: `make go-host`, which runs
   `tools/gen_go_host.sh` and needs `buf` and an empty output directory. It
   takes about 14 minutes and 14 GB of memory. The script pins Go 1.26.5
   because the translator reads the assembly output of the Go compiler and
   cannot read the jump tables of Go 1.27 on amd64. This concerns the
   generation only; the modules here declare `go 1.25`.
3. Split the output into the nested modules:
   `python3 tools/split_bundle.py build/wasm2go-host/internal/wasm2go <this repository> <version>`.
   It replaces the generated files, writes each `go.mod`, stops if a module is
   over the 500 MiB limit, and prints the tags in the order to create them
   (dependencies first).

The settings and the reasons for them are in `tools/gen_go_host.sh`; the log
of each version is in go-spanner-analyzer's `PROGRESS.md`.

## License

Apache-2.0. Upstream (Google) attribution is in `NOTICE` and
`THIRD_PARTY_NOTICES.txt`. "Spanner" is a trademark of Google LLC; this
project is independent and not affiliated with or endorsed by Google.
