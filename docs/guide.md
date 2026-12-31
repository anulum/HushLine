<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Commercial license available -->
<!-- © Concepts 1996–2026 Miroslav Šotek. All rights reserved. -->
<!-- © Code 2020–2026 Miroslav Šotek. All rights reserved. -->
<!-- ORCID: 0009-0009-3560-0851 -->
<!-- Contact: www.anulum.li | protoscience@anulum.li -->
<!-- HUSHLINE — public documentation -->

# Hushline usage guide

## Core behavior

`mute` is the command execution entry point. It accepts a child command after
`--` and rewrites each output line using compiled redaction and shaping rules.

### Output filters

- ECMA-48 ANSI control sequences (CSI, OSC, DCS/SOS/PM/APC, charset designators,
  and 2-byte escapes) are removed to a fixed point by default, including after
  silence rewrites so nested or reassembled escapes cannot bypass redaction.
- Patterns from `mask_patterns` (including AWS `AKIA`/`ASIA`, `sk-*` API keys,
  GitHub classic/fine-grained tokens, and GitLab PATs by default) are replaced
  with `***`.
- `silence_rules` are regex replacement operations applied in configured order.
- `line_width` truncates lines to at most the configured UTF-8 byte ceiling on
  a valid character boundary across all four cores.
- `max_lines` truncates output stream after the configured number of lines.

### Error path behavior

If `preserve_errors` is true (the default), stderr is passed through the same line muting
pipeline. If false, stderr is consumed and dropped. Only the user's global profile may set
`preserve_errors` to false; a repository-local profile cannot switch stderr off.

### Profile trust boundary and permit enforcement

Global profiles (`$XDG_CONFIG_HOME/hushline/profile.json`) hold full user
authority. Repository-local profiles (`<cwd>/.hushline/profile.json`) are
applied monotonically: they may append mask or silence rules and tighten
`max_lines`, `line_width`, `strip_ansi`, `preserve_errors`, or `require_permit`,
but cannot relax security controls or switch `preserve_errors` off when set by
defaults or the user's global profile.

When `require_permit` is true, command execution is blocked unless the
canonical target directory has a permit marker in the user's private permit
store (`$XDG_CONFIG_HOME/hushline/permits/<sha256>.permit`). Files committed
inside a repository (such as `.hushline/permitted`) are never trusted.

`permit allow` writes the user-scoped permit marker for the provided path or
current directory by default. `permit status` reports marker presence.

## Runtime paths

Global profile:

`$XDG_CONFIG_HOME/hushline/profile.json`

Local profile (monotonic hardening only):

`<cwd>/.hushline/profile.json`

Permit store:

`$XDG_CONFIG_HOME/hushline/permits/<sha256(canonical_path)>.permit`

## CLI options reference

`hushline mute`

- `--max-lines <N>`
- `--max-width <N>`
- `--raw` to bypass all muting
- `--pipe-errors=<bool>` to override `preserve_errors` for one run and route or discard stderr
- `--timeout <seconds>`

`hushline manifest`

- `init [--global|--local]` writes defaults to target profile.
- `show` prints global and local profile locations.

`hushline permit`

- `status` checks permit marker state.
- `allow [path]` writes permit marker at `<path>` or current directory.

## Minimal integration pattern

```bash
hushline mute --timeout 30 --max-lines 1500 -- /usr/bin/python3 -m example.task
```

Use this command shape wherever prompt-chain stages execute shell commands.

## Project operations

- Development and verification gates: `docs/development.md`.
- Release evidence process: `docs/release.md`.
