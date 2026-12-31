<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Commercial license available -->
<!-- © Concepts 1996–2026 Miroslav Šotek. All rights reserved. -->
<!-- © Code 2020–2026 Miroslav Šotek. All rights reserved. -->
<!-- ORCID: 0009-0009-3560-0851 -->
<!-- Contact: www.anulum.li | protoscience@anulum.li -->
<!-- HUSHLINE — public documentation -->

# Changelog

All notable changes to this project are documented here. The format follows
Keep a Changelog, and the project adheres to Semantic Versioning.

## [Unreleased]

### Documentation

- Added `ARCHITECTURE.md`: the four parts of a core, the order of the rules, the trust
  boundaries and the exit codes. The README now names the user's private permit store;
  it had named a file inside the repository, which no core trusts.
- The README ends with the PROTOSCIENCE, ANULUM and Fortis Studio logos at fixed
  heights. `docs/assets/brand/` carries the owner's brand kit (PROTOSCIENCE, the
  ANULUM "aaa" mark and the AGENTIC emblem and logo) as byte-identical copies
  with `SHA256SUMS`, licensed as owner-supplied marks.

### Security

- The Python package is published as a trusted publisher, after an approval in the
  `pypi` environment. The stored token is no longer used, a manual start no longer
  publishes, and the tag has to name the version of the package.
- Every workflow job has a time limit, so a stuck one no longer runs for six hours.
- Raised urllib3 to 2.8.1 in the development and audit locks of the Python core.
  The advisory that it repairs stands only in the repository of the package, so no
  audit tool reports it. HushLine itself does not install urllib3.
- Raised msgpack to 1.2.4, platformdirs to 4.16.0 and filelock to 4.7.0 in the audit
  lock of the Python core, for advisories of the same kind. Only the audit tool uses
  them.
- Raised docutils to 0.23.2 in the development lock of the Python core, for
  GHSA-c3cf-rq9c-2hg9 and GHSA-v94f-35v7-v735. The check of the package description
  uses it; HushLine itself does not install it.
- Kept caller-supplied unknown commands, unknown manifest/permit actions, and
  permit paths out of command reports across all four cores (Go, Python, Rust,
  Node), emitting a fixed label and 16-hex SHA-256 reference digest (`ref <sha256[:16]>`)
  in byte-identical lockstep.
- Hardened all four cores (Go, Python, Rust, Node) to strip full ECMA-48 escape
  sequences (CSI, OSC, DCS/SOS/PM/APC, charset designators, and 2-byte escapes)
  to a fixed point before redaction and again after silence rules, preventing
  nested-ANSI secret splitting and escape reassembly, and expanded default
  `mask_patterns` to cover AWS `AKIA`/`ASIA`, `sk-*` (`sk-proj-*`, `sk-ant-*`),
  GitHub classic/fine-grained tokens (`gh[pousr]_*`, `github_pat_*`), and GitLab
  PATs (`glpat-*`).
- Fixed the Go core's `line_width` truncation to step back to a valid UTF-8
  rune boundary, achieving byte-identical UTF-8 parity with the Python, Rust,
  and Node cores.
- Enforced a monotonic trust boundary on repository-local `.hushline/profile.json`
  files across all four cores so untrusted repositories cannot disable
  `strip_ansi`, disable global `require_permit`, or relax output bounds, and
  moved permit markers into the user's private configuration store
  (`$XDG_CONFIG_HOME/hushline/permits/<sha256>.permit`) so committed repository
  files cannot self-permit execution.
- Hardened `action.yml` to build the Go binary inside `${{ github.action_path }}`
  with `GOWORK=off` and to frame `GITHUB_OUTPUT` values with a per-invocation
  random delimiter verified absent from command output.
- Expanded `SECURITY.md` with supported versions, explicit private reporting
  routes (`protoscience@anulum.li` and GitHub Security Advisories), a 72-hour
  acknowledgement SLA, consumer-side artefact verification commands, and an
  explicit reproducible-build scope statement.

### Added

- Native Go fuzz targets (`FuzzMuterApply`, `FuzzTruncateUTF8`,
  `FuzzParseMuteOptions`, and `FuzzParseManifestInitOptions`) and matching
  deterministic property-fuzz suites in the Rust, Python, and Node cores
  pinning ECMA-48 escape removal, default secret redaction, valid UTF-8
  truncation, idempotence, and `--` flag-barrier preservation.
- Aligned Python, Rust, and Node CLI flag parsers with Go's `flag` package on
  three-dash syntax, empty flag names, and signed 64-bit integer bounds.
- A blocking advisory audit of every committed dependency lock in CI
  (`lock-audit` job: `npm audit` for the Node core, `cargo audit` for the Rust
  core, `pip-audit` for the Python tooling locks), with control locks that must
  fail the audit and a policy test that pins the audit commands.
- Hash-locked Python tooling for CI and publishing
  (`cores/core-python/requirements/`), a Dependabot configuration, and REUSE
  annotations covering the requirements lock inputs and locks.
- The tests of the Go core also run on the newest Go release, those of the Python core
  on Python 3.15, and those of the Node core on the newest LTS line of Node.js. The
  oldest supported versions stay Go 1.22, Python 3.11 and Node.js 22.
- Text and data mining reservation (EU DSM Art. 4(3)).

### Changed

- Migrated `cores/core-python/pyproject.toml` to PEP 639 SPDX license metadata
  (`license = "AGPL-3.0-or-later"`, `setuptools>=77.0`, removing the deprecated
  license classifier) and aligned `cores/core-python/README.md` with
  hash-locked `dev.txt` installation and `python -m build --no-isolation`.
- Pinned `setuptools` and `wheel` with hashes in
  `cores/core-python/requirements/dev.txt` and switched CI and Python release
  packaging workflows to `python -m build --no-isolation` so PEP 517 never
  resolves an unpinned build environment.
- Migrated `cores/core-node/tsconfig.json` from deprecated `commonjs`/`node`
  resolution to `nodenext`/`nodenext` for TypeScript 7 compatibility and
  removed the `typescript` major-update ignore rule in `.github/dependabot.yml`.
- The Node core is built with TypeScript 7.1.2 instead of 5.9.3. The JavaScript
  that it ships does not change by a byte.
- Aligned the Go module path in `go.mod` and internal Go imports from
  `github.com/local/hushline` to the canonical repository path
  `github.com/anulum/HushLine`.
- Unified the Rust and Node package names to `hushline` on crates.io and npm.
- Every external GitHub Action is pinned by commit hash; a policy test refuses
  tag and branch references and `pip install` without hashes.
- Rust core lock: every crate at its newest release, among them `regex` 1.13.2,
  `serde` 1.0.230 and `serde_json` 1.0.157.
- Node dev lock: `typescript` 7.1.2, `@types/node` 22.20.8; Python tooling locks:
  every package at its newest release, among them `coverage` 7.18.1,
  `cryptography` 51.0.1, `pip` 26.3.1 and `pytest` 9.2.0.
- Workflows: every pinned action updated to its current release (`checkout`
  7.0.1, `setup-go` 7.1.0, `setup-node` 7.2.0, `setup-python` 7.1.0,
  `upload-artifact` 7.0.2, `upload-pages-artifact` 5.0.1, `codecov-action` 7.2.0,
  `scorecard-action` 2.6.0, `codeql-action` 4.39.7, `gh-action-pypi-publish`
  1.14.3, `install-action` 2.91.10).
- Updated `CITATION.cff` and this changelog to align with all tagged releases
  through `v0.1.7`.

### Fixed

- `hushline mute` now honours `preserve_errors` from the merged profile across
  the Go, Python, Rust, and Node cores unless `--pipe-errors` is given for that
  run, accepting `preserve_errors: false` only from the user's global profile so
  a repository-local profile cannot switch stderr off.

## [0.1.7] - 2026-06-20

### Added

- GitHub Action self-test workflow (`.github/workflows/action-selftest.yml`)
  exercising the composite action end to end.
- Exposed the shaped command output via the GitHub Action `output` step output.

## [0.1.6] - 2026-06-20

### Added

- Composite GitHub Action (`action.yml`) wrapping the Go core for CI workflows.
- Repository funding links, header banner graphic, and OpenSSF Best Practices,
  Zenodo DOI, and Codecov documentation badges.

## [0.1.5] - 2026-06-20

### Added

- Python core (`hushline_core`): full implementation of the command contract,
  stdlib only, with a 100% branch-covered test suite and non-empty wheel
  distribution (`python-core-v0.1.5`).
- Rust core: full implementation of the command contract with unit and
  integration tests.
- Node core: full implementation of the command contract with a `node --test`
  suite.
- Side-by-side 4-core benchmarks with cross-core byte-parity verification and
  committed results (`benchmarks/results/core_latency.json`).
- Four-core CI workflow, OpenSSF Scorecard workflow, `LICENSE`,
  `LICENSES/AGPL-3.0-or-later.txt`, `REUSE.toml`, `CITATION.cff`,
  `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, and this changelog.

### Changed

- Python core packaging now builds a non-empty distribution containing
  `hushline_core` so the published wheel carries the implementation.
- README and developer documentation cleaned of internal layout references.

## [0.1.0] - 2026-05-31

### Added

- Go reference core: `mute`, `manifest`, `permit`, and `version` commands.
- Default profile with ANSI stripping, secret redaction, and output bounds.
- GitHub release with binary, SBOM, and checksums.
- Production-readiness documentation and release runbooks.
