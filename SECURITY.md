<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Commercial license available -->
<!-- © Concepts 1996–2026 Miroslav Šotek. All rights reserved. -->
<!-- © Code 2020–2026 Miroslav Šotek. All rights reserved. -->
<!-- ORCID: 0009-0009-3560-0851 -->
<!-- Contact: www.anulum.li | protoscience@anulum.li -->
<!-- HUSHLINE — security policy -->

# Security Policy

Hushline has no network reporting, no external telemetry, and no usage analytics.
It runs strictly locally to filter, redact, and bound child-command stdout and
stderr across four independent language cores (Go, Rust, Python, and Node).

## Supported versions

Only the latest release on the `0.1.x` line receives security fixes. Older
versions are not maintained; upgrade to the latest release.

| Component | Supported runtime baseline |
| --- | --- |
| Go reference core | Go 1.22 or newer (CI qualifies 1.22 and the newest release) |
| Python core (`hushline_core`) | Python 3.11 or newer (CI qualifies 3.12 and 3.15) |
| Rust core | Current stable Rust toolchain |
| Node core | Node.js 22 LTS (CI qualifies 22 and the newest LTS line) |

## Reporting a vulnerability

Please report security issues privately — do **not** open a public issue or
public pull request.

- Preferred: open a private
  [GitHub Security Advisory](https://github.com/anulum/HushLine/security/advisories)
  on `anulum/HushLine`.
- Or email `protoscience@anulum.li` with `[SECURITY]` in the subject line.

You can expect an acknowledgement within 72 hours and, for a confirmed
vulnerability, a remediation plan with a target timeline based on severity.

## Security model and trust boundaries

- **Fixed-point ECMA-48 escape removal:** When `strip_ansi` is enabled (the
  default), all four cores strip CSI, OSC, DCS/SOS/PM/APC, charset designator,
  and 2-byte escape sequences to a fixed point before secret redaction and again
  after silence rules so nested or reassembled escape sequences cannot bypass
  redaction.
- **Default secret redaction:** All four cores share identical default
  `mask_patterns` covering AWS access keys (`AKIA*`, `ASIA*`), `sk-*` API keys
  (`sk-proj-*`, `sk-ant-*`), GitHub classic and fine-grained personal access
  tokens (`gh[pousr]_*`, `github_pat_*`), and GitLab PATs (`glpat-*`). Always
  vet and extend redaction patterns for environment-specific credentials before
  sharing logs.
- **Monotonic local profiles:** User global profiles
  (`$XDG_CONFIG_HOME/hushline/profile.json`) hold full operator authority.
  Repository-local `.hushline/profile.json` files are applied monotonically:
  they may append redaction/silence rules and tighten output bounds or permit
  requirements, but cannot disable `strip_ansi`, disable `preserve_errors`,
  disable global `require_permit`, or relax output ceilings.
- **User-scoped permit store:** Directory permit markers live exclusively in the
  user's private configuration directory
  (`$XDG_CONFIG_HOME/hushline/permits/<sha256>.permit`). Committed repository
  files such as `.hushline/permitted` are never trusted. Keep
  `$XDG_CONFIG_HOME/hushline` local and owner-only (`0700`/`0600`).
- **Continuous fuzzing and parity:** Go native fuzz targets (`FuzzMuterApply`,
  `FuzzTruncateUTF8`, `FuzzParseMuteOptions`, `FuzzParseManifestInitOptions`)
  and matching property-fuzz suites in Rust, Python, and Node continuously pin
  escape removal, secret redaction, UTF-8 boundary truncation, idempotence, and
  `--` flag-barrier preservation.

## Consumer-side artefact verification

Signing or publishing an artefact alone is insufficient; consumers should verify
downloaded release artefacts against the expected source tag and SHA-256
checksums before executing them:

```bash
# 1. Verify the downloaded binary/archive against the release checksums file
sha256sum --check --ignore-missing SHA256SUMS

# 2. Verify the release manifest commit against the repository tag
git fetch origin --tags
git rev-parse v0.1.7^{commit}

# 3. Inspect the accompanying CycloneDX SBOM before deployment
#    (hushline-<version>.cdx.json emitted by tools/build_go_release_evidence.sh)
```

From the next release onward, release tags are annotated and signed with the
maintainer's release-signing SSH key (`git tag -v <tag>`). Historical published
tags (`v0.1.0` through `v0.1.7` and `python-core-v0.1.5`) are immutable and are
not rewritten.

## Reproducible build scope

Go release binaries built via `tools/build_go_release_evidence.sh` use
`-trimpath` and `-buildvcs=false` to remove local filesystem paths and VCS
stamps from the compiled binary. However, full bit-for-bit cross-host build
reproducibility across all four language toolchains (Go, Rust, Python, and
Node) has **not** yet been formally qualified; reproducing an artefact bit for
bit currently requires matching the exact compiler/interpreter version, target
architecture, and committed lockfiles (`Cargo.lock`, `package-lock.json`, and
`cores/core-python/requirements/*.txt`).
