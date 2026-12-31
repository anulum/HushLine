<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Commercial license available
© Concepts 1996–2026 Miroslav Šotek. All rights reserved.
© Code 2020–2026 Miroslav Šotek. All rights reserved.
ORCID: 0009-0009-3560-0851
Contact: www.anulum.li | protoscience@anulum.li
HUSHLINE — architecture
-->

# Architecture

Hushline runs one command and shapes what it prints before the caller sees it. It masks
secrets, removes terminal escapes, bounds the output and passes the exit code on. It is one
program without a service, a network connection or stored output.

## Path of one command

`hushline mute -- <command>` goes through four parts. Each core has the same four, under
the same names.

```mermaid
graph LR
    A["engine<br/>parse options"] --> B["config<br/>merge profiles, check the permit"]
    B --> C["muter<br/>compile the rules"]
    C --> D["pipeline<br/>run the child, shape each line"]
    D --> E["stdout, stderr and exit code"]
```

| Part | Responsibility | Go reference |
| --- | --- | --- |
| engine | commands and options, messages, exit codes of Hushline's own refusals | `pkg/hushline/engine` |
| config | defaults, both profiles and their trust, permit store | `pkg/hushline/config` |
| muter | order and application of the rules to one line | `pkg/hushline/muter` |
| pipeline | child process, both streams, limit of lines, timeout | `pkg/hushline/pipeline` |

The pipeline reads stdout and stderr at the same time, line by line, so a child that fills
one stream cannot block the other. Nothing is written to disk.

## Order of the rules

For each line the muter

1. removes terminal escapes, again and again until none is left to remove;
2. applies the mask patterns, which replace a secret by `***`;
3. applies the silence rules, which shorten noise;
4. removes escapes that a silence rule has joined together, and masks once more;
5. cuts the line to the configured width, never inside a UTF-8 character.

Escapes go first, because an escape in the middle of a token would hide it from the
patterns. A pattern sees one line: a secret spread over several lines is not recognised.

`--raw` leaves these five steps out. The limit of lines holds for stdout with `--raw` too.

## Whom Hushline trusts

| Input | Trust | Consequence |
| --- | --- | --- |
| built-in defaults | full | token formats of common providers are masked without a profile |
| global profile in the user's configuration directory | full | may relax and tighten |
| `.hushline/profile.json` in the working directory | none, it can come with a repository | may add patterns, lower limits, keep stderr on (`preserve_errors: true`), and ask for a permit; cannot relax any of them or switch stderr off |
| permit marker | the user's own store alone | a marker inside a repository counts for nothing |
| output of the child | none | shaped, never executed or interpreted |

The profile key `preserve_errors`, on by default, decides whether stderr passes through the
muting pipeline or is drained. Only the user's global profile may set `preserve_errors` to
`false`; a repository-local profile cannot switch stderr off. Passing `--pipe-errors`
overrides `preserve_errors` for one run.

When `require_permit` is on, a command runs only in a directory the user has allowed. The
marker's name is the SHA-256 digest of the directory's real path, so a symbolic link leads
to the same marker.

Hushline is no sandbox. The child runs with the rights of the caller and may write files or
use the network as before; only the two streams are shaped. The mask patterns recognise
known formats, so an unknown one needs a pattern of its own. [SECURITY.md](SECURITY.md)
states what is in scope.

## Exit codes of `mute`

| Code | Meaning |
| --- | --- |
| code of the child | the child ended by itself |
| 1 | a profile or a pattern is invalid, or the child was ended by a signal |
| 2 | wrong options, no command, or the command could not be started |
| 3 | the directory has no permit |
| 124 | the time limit was reached |

## Four cores, one contract

The Go core at the root of the repository is the authority for behaviour. The Rust, Python
and Node cores in `cores/` implement the same contract independently and share no code with
each other. A change of behaviour lands in all four at once, and the contract tests of each
core state the same outcomes. [cores/README.md](cores/README.md) holds the contract and
[cores/selection_policy.md](cores/selection_policy.md) the choice between them.

Independent cores cost four implementations of each change. In return a user installs one
package of the language at hand, the Python and Node cores need nothing but their standard
library, and a mistake in one core shows up as a difference to the others.

The GitHub Action (`action.yml`) builds the Go core from the checked-out source and runs one
command through it. It installs no released binary.

## Where it is checked

`ci` builds and tests each core, holds the coverage gate and audits every lock;
`action-selftest` runs the Action itself. Property tests feed the muter and the option parser
with generated input. [docs/development.md](docs/development.md) lists the commands.
