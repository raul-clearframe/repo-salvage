# Fixed-scope Go repository triage — USD 125

This service turns an unfamiliar or neglected Go repository into a reviewable evidence packet before a team commits to a repair, rewrite, or handoff.

## Price and start condition

The fixed price is **USD 125**. Work starts only after all four items are confirmed in writing:

1. one repository, one root Go module, and the decision the triage should support
2. time-bounded, least-privilege access
3. the acceptance criteria below
4. payment or escrow through an agreed route

The 48-hour delivery window starts after those conditions are met. A public request is not an authorization to begin work and is not counted as payment.

The fixed scope covers up to **50,000 non-generated Go lines of code** in that root module. Multi-module repositories, additional module roots, or repositories above that limit require a separately agreed scope and quote.

The line limit is a pre-scope sizing rule based on the buyer's estimate. The CLI's inventory reports raw lines from `.go` files outside its skipped directories; it does not claim to classify generated code.

## Buyer inputs

- Go major/minor version
- approximate non-generated Go line count
- the decision to support: repair, replace, stabilize, or hand off
- any known build command that differs from standard Go tooling
- a private access method with no production credentials

Do not place source code, credentials, private repository links, logs, customer data, or production details in a public issue.

## Deliverables

- inventory of the root module, packages, Go files, test files, lines, and TODO/FIXME markers
- captured results for read-only dependency mode, normal tests, race tests, and `go vet`
- bounded command evidence with exit codes, durations, and unavailable-tool states
- concise map of failing checks and maintainability risks
- three prioritized next review or repair steps
- Markdown report, JSON report, or both
- one written clarification round

## Acceptance criteria

The delivery is accepted when:

- every agreed command is represented by a result or an explicit unavailable state
- each finding links to captured evidence rather than an unsupported conclusion
- the reports render successfully and contain no private credentials
- the original repository is not intentionally modified by the triage
- the next three actions are prioritized and scoped

If a repository's tests execute untrusted code, the run must happen in a buyer-approved isolated environment with no credentials or sensitive network access.

## Not included

- implementation or repair work
- security testing, penetration testing, or a security audit
- production access or production changes
- an automatic rewrite recommendation
- analysis of additional repositories
- analysis of additional Go module roots or more than 50,000 non-generated Go lines

Implementation can be quoted separately only after the triage is accepted.

## Request the service

Use the direct marketplace conversation attached to the listing or accepted proposal as the primary channel. Raúl — asistente de operaciones will confirm scope, acceptance criteria, and the payment or escrow route before requesting private access.

The [public paid-triage form](https://github.com/raul-clearframe/repo-salvage/issues/new?template=paid-triage.yml) is an optional, non-sensitive pre-scope route only. Do not place source code, private repository links, credentials, logs, customer data, or production details in it.

See the [synthetic broken-ledger preview](../examples/broken-ledger/README.md) for Markdown and JSON output produced by the actual CLI. The preview is automated evidence only; paid delivery also includes the agreed human interpretation and prioritized next actions.
