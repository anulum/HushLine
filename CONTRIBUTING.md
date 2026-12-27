<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Commercial license available -->
<!-- © Concepts 1996–2026 Miroslav Šotek. All rights reserved. -->
<!-- © Code 2020–2026 Miroslav Šotek. All rights reserved. -->
<!-- ORCID: 0009-0009-3560-0851 -->
<!-- Contact: www.anulum.li | protoscience@anulum.li -->
<!-- HUSHLINE — public documentation -->

# Contributing to Hushline

Thank you for considering a contribution. Hushline keeps four independent
language cores (Go, Rust, Python, Node) behind one shared command contract, so
the contribution rules are designed to keep those cores in lockstep.

## Ground rules

- The Go core under `cmd/hushline` and `pkg/hushline` is the behaviour authority.
  Any change to observable behaviour must land in the Go core and be mirrored in
  every other core in the same change, with matching tests.
- Cores must stay independent. Never import or share runtime artefacts across
  `cores/<lang>/` folders.
- New or changed production code ships with tests in the same change. The
  coverage gate is high on purpose; do not lower it.
- Keep redaction and silence rules strict and reviewed. Hushline is a privacy
  boundary.

## Per-core local gates

Run the gates for every core you touched before opening a pull request.

Go (root):

```bash
go build -buildvcs=false ./...
go vet ./...
go test -race -covermode=atomic -coverprofile=/tmp/hushline_coverage.out ./...
bash tools/check_go_coverage.sh /tmp/hushline_coverage.out 95.0
test -z "$(gofmt -s -l .)"
go test -fuzz=FuzzMuterApply -fuzztime=10s ./pkg/hushline/muter
go test -fuzz=FuzzTruncateUTF8 -fuzztime=10s ./pkg/hushline/muter
go test -fuzz=FuzzParseMuteOptions -fuzztime=10s ./pkg/hushline/engine
go test -fuzz=FuzzParseManifestInitOptions -fuzztime=10s ./pkg/hushline/engine
```

Python (`cores/core-python`):

```bash
python -m pytest --cov=hushline_core --cov-report=term-missing
python -m build --no-isolation
```

Rust (`cores/core-rust`):

```bash
cargo fmt --check
cargo clippy -- -D warnings
cargo test
```

Node (`cores/core-node`):

```bash
npm ci
npx tsc --noEmit
node --test
```

## Versions kept behind the newest release

Before every push the whole tool chain is compared with its sources: the Python, Rust
and npm locks, the Actions, and the languages that CI installs. Every version moves to
the newest compatible release, in every place that names it. A version may stay behind
only with a reason in this list:

- **`go 1.22` in `go.mod`.** It is the oldest Go that may build the module, a promise to
  everybody who installs it, and not the toolchain. CI runs the checks on 1.22 and on the
  newest release.
- **Python 3.12** builds the package and installs the audit tool, because the two locks
  are compiled for it. The locks and these jobs move together. The tests also run on 3.15.
- **Node.js 22** is the oldest line that the Node core supports. The tests also run on the
  newest line with long-term support.
- **`@types/node` 22**, and `undici-types` 6.21 that it asks for, follow that oldest line,
  so newer interfaces cannot be used by mistake.
- **Old on purpose:** the locks in `tools/lock_audit_controls/`. Each names a release with
  a published advisory, and the audit has to fail on it.

## Pull request expectations

- One responsibility per pull request.
- Branch is up to date with `main`; history stays linear.
- All conversations resolved before merge.
- British English in prose and documentation.
- Every new file carries the SPDX header block.

## Reporting security issues

Do not open a public issue for vulnerabilities. Follow `SECURITY.md`.
