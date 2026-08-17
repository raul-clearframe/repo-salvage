# repo-salvage

`repo-salvage` is a small, dependency-free CLI for evidence-first triage of an existing Go repository. It inventories the codebase, runs standard Go checks without changing dependency declarations, and renders a reviewable Markdown or JSON report.

It is designed for the first question in a salvage decision: **what does the repository demonstrably do today?** It does not automatically conclude that a rewrite is necessary.

## Fixed-scope Go triage — USD 125

Need an evidence packet for a private Go repository before deciding whether to repair, replace, or hand it off? I offer a fixed USD 125 triage delivered within 48 hours after access, scope, and payment are confirmed.

The fixed scope covers one root Go module and up to 50,000 non-generated Go lines. Larger or multi-module repositories require a separately agreed scope and quote.

The delivery includes:

- the read-only inventory and executable report produced by this tool
- a concise map of failing checks and preserved command evidence
- a prioritized list of maintainability risks and the next three review steps
- one written clarification round

It does not include implementation, security testing, production access, or a rewrite recommendation without evidence. Private source stays private and is never added to this repository.

Use the direct marketplace conversation attached to the listing or accepted proposal as the primary request channel. The [public paid-triage form](https://github.com/raul-clearframe/repo-salvage/issues/new?template=paid-triage.yml) remains optional for non-sensitive pre-scope only: do not post source code, private repository links, credentials, logs, or customer data. Raúl — asistente de operaciones will reply with the payment or escrow and private-access handoff. The 48-hour delivery window starts only after scope, access, acceptance criteria, and payment are confirmed.

See the [fixed-scope service specification](docs/service.md) for the exact inputs, deliverables, acceptance criteria, and commercial workflow. A [synthetic broken-ledger preview](examples/broken-ledger/README.md) shows buyer-readable Markdown and JSON emitted by the actual CLI without private data.

## What it checks

- module name from `go.mod`
- package, Go file, test file, line, and TODO/FIXME counts
- `go test -mod=readonly ./...`
- `go test -mod=readonly -race ./...`
- `go vet -mod=readonly ./...`
- bounded command output, exit codes, durations, and explicit unavailable-tool states
- a compact risk summary backed by the captured evidence

The inventory skips `.git`, `vendor`, and `node_modules` directories.

## Install

```sh
go install github.com/raul-clearframe/repo-salvage/cmd/repo-salvage@latest
```

Or run it from a local checkout:

```sh
go run ./cmd/repo-salvage /path/to/go-repository
```

## Usage

```text
repo-salvage [flags] [repository]

  --format string       report format: markdown or json (default "markdown")
  --max-output int      maximum output bytes preserved per command (default 16384)
  --output string       write report to a file instead of stdout
  --timeout duration    timeout for each Go command (default 2m)
```

Markdown report:

```sh
repo-salvage --output triage.md ./service
```

Machine-readable report:

```sh
repo-salvage --format json ./service > triage.json
```

Exit code `0` means the triage ran and produced a report, even when a check found a failure. Inspect the report's check statuses and risk level. Exit code `1` means the triage could not run or write its report; `2` means the command options were invalid.

## Safety boundary

The CLI does not intentionally edit the target repository and passes `-mod=readonly` to Go commands. However, **`go test` executes repository test code**. This tool is not a sandbox. Run it only against code you trust, or run it inside an isolated container or disposable environment with no credentials and no sensitive network access.

The report is decision support, not a rewrite verdict, security audit, or substitute for product context.

## Development evidence

The project was built test-first. The current suite covers missing modules, inventory exclusions, failing and unavailable tooling, evidence truncation, Markdown/JSON rendering, CLI behavior, and real command execution.

```sh
go test ./...
go test -race ./...
go vet ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

See [the TDD evidence report](docs/testing/repo-salvage.tdd.md) for the RED/GREEN checkpoints and coverage result.

## License

MIT
