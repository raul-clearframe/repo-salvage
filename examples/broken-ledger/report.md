# Go repository triage

- Module: `example.com/broken-ledger`
- Root: `/tmp/repo-salvage-buyer-preview`
- Generated: `2026-08-14T16:52:10Z`
- Observed risk: **HIGH**

## Inventory

| Packages | Go files | Test files | Lines | TODO/FIXME |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 2 | 1 | 32 | 1 |

## Executable evidence

### go test — FAIL

Command: `go test -mod=readonly ./...`

Exit code: `1` · Duration: `2079 ms`

    --- FAIL: TestNet (0.00s)
        ledger_test.go:14: Net() = -75; want 75
    FAIL
    FAIL	example.com/broken-ledger	0.286s
    FAIL

### go test -race — FAIL

Command: `go test -mod=readonly -race ./...`

Exit code: `1` · Duration: `5202 ms`

    --- FAIL: TestNet (0.00s)
        ledger_test.go:14: Net() = -75; want 75
    FAIL
    FAIL	example.com/broken-ledger	0.288s
    FAIL

### go vet — PASS

Command: `go vet -mod=readonly ./...`

Exit code: `0` · Duration: `545 ms`

## Findings

- **tests-failing** (high): The test suite failed. Evidence: go test exited with code 1
- **race-check-failing** (high): The race-enabled test suite failed. Evidence: go test -race exited with code 1
- **todo-markers** (low): Found 1 TODO or FIXME marker(s).

## Limitation

This triage preserves read-only evidence and does not decide whether a rewrite is required. A maintainer must interpret the results in the repository's product and operational context.
