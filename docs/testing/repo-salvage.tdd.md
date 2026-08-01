# repo-salvage TDD evidence

## Source and user journeys

The journeys were derived for this implementation; no external plan file was used.

1. As a maintainer inheriting a Go repository, I want a read-only inventory and executable evidence so that I can decide what deserves deeper review.
2. As a reviewer, I want failed and unavailable checks represented honestly so that missing evidence is not mistaken for a pass.
3. As a buyer, I want Markdown and stable JSON output so that I can review the result or feed it into another workflow.
4. As an operator, I want time and output bounds so that a noisy repository cannot produce an unbounded report.

## Checkpoints

### RED

- Commit: `7383f11 test: define repo salvage audit behavior`
- Command: `go test ./...`
- Result: FAIL at compile time because the newly exercised production symbols (`Run`, `Config`, `CommandResult`, reporting functions, and CLI option handling) did not yet exist.
- Interpretation: valid compile-time RED caused by the intentionally missing implementation, not by a syntax or environment error.

### GREEN

- Commit: `0bcdbb9 feat: add read-only Go repository triage`
- Command: `go test ./...`
- Result: PASS in `cmd/repo-salvage`, `internal/audit`, and `internal/report`.
- Interpretation: the same target that produced RED passed after the minimum production implementation was added.

## Test specification

| # | What is guaranteed | Test target | Type | Result |
|---|---|---|---|---|
| 1 | A directory without `go.mod` is rejected explicitly | `TestRunRejectsDirectoryWithoutGoModule` | Unit | PASS |
| 2 | Go files, test files, package directories, lines, and markers are inventoried while ignored directories are skipped | `TestRunInventoriesRepositoryAndExecutesReadonlyChecks` | Integration | PASS |
| 3 | Test, race, and vet checks use `-mod=readonly` and the configured root | `TestRunInventoriesRepositoryAndExecutesReadonlyChecks` | Unit | PASS |
| 4 | Failing checks retain bounded evidence and create explicit findings | `TestRunReportsFailedChecksWithoutHidingEvidence`, `TestRunTruncatesCommandOutputAtConfiguredLimit` | Unit | PASS |
| 5 | Missing executables become unavailable/unknown evidence instead of false passes | `TestRunMarksUnavailableToolingAsUnknownEvidence`, `TestExecRunnerMarksMissingExecutableUnavailable` | Unit + integration | PASS |
| 6 | The real runner preserves success, nonzero exits, output, and duration | `TestExecRunnerCapturesSuccessfulCommand`, `TestExecRunnerPreservesNonzeroExitEvidence` | Integration | PASS |
| 7 | Markdown contains decision evidence and an explicit limitation | `TestMarkdownIncludesDecisionEvidenceAndLimitations` | Unit | PASS |
| 8 | JSON exposes a stable schema version and module | `TestJSONUsesStableSchema` | Unit | PASS |
| 9 | CLI defaults, format validation, JSON output, and startup errors behave predictably | tests in `cmd/repo-salvage/main_test.go` | Unit | PASS |
| 10 | A complete self-audit runs test, race, and vet checks successfully | `go run ./cmd/repo-salvage --format json .` | End-to-end | PASS |

## Coverage and full verification

- Command: `go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out`
- Statement coverage: **90.6%** total.
- Package results: CLI 91.7%, audit 88.2%, report 97.4%.
- No tests are skipped or disabled.
- The CLI `main` process boundary and a few operating-system error branches remain intentionally uncovered; every package is covered above 80% and the real command runner is covered at 100%.

The final publication gate also runs `go build`, `go vet`, `go test`, `go test -race`, formatting, a secret-pattern scan, and a Git diff review. Those results are recorded in the release commit and CI history.

## Safety gap

`go test` executes target-repository test code. `repo-salvage` is read-only with respect to its own intended operations and dependency declarations, but it is not a sandbox. Untrusted repositories must be audited inside an isolated, disposable environment.
