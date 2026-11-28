# SPDX-License-Identifier: AGPL-3.0-or-later
# Commercial license available
# © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
# © Code 2020–2026 Miroslav Šotek. All rights reserved.
# ORCID: 0009-0009-3560-0851
# Contact: www.anulum.li | protoscience@anulum.li
# HUSHLINE — Python core property-fuzz tests mirroring Go native fuzz targets

"""Deterministic property-fuzz suites for the Python muter and flag parser."""

from __future__ import annotations

import random
import re

import pytest

from hushline_core import config, engine, muter

_DEFAULT_CFG = config.default_profile()
_MASK_PATTERNS = [re.compile(pattern) for pattern in _DEFAULT_CFG.mask_patterns]

_FRAGMENTS = (
    "plain ",
    "\x1b[31m",
    "\x1b[0m",
    "\x1b[\x1b[0m31m",
    "\x1b]0;title\x07",
    "\x1b]8;;https://example.test\x1b\\",
    "\x1bP1$r\x1b\\",
    "\x1b(B",
    "\x1b7",
    "\x1b",
    "sk-abcdefghij",
    "klmnopqrstuvwxyz",
    "AKIA01234567",
    "89ABCDEF",
    "ASIA01234567",
    "sk-proj-abc123_def456_ghi7890",
    "sk-ant-api03-abcdefghijklmnopqrstuvwx",
    "ghp_" + "a" * 36,
    "github_pat_" + "B" * 22,
    "glpat-" + "c" * 20,
    "aéb",
    "🔐🚀",
    "秘密",
    "\n",
    "\n\n",
)


def test_muter_fuzz_properties_across_1000_adversarial_inputs() -> None:
    """Assert escape removal, secret redaction, valid UTF-8, byte cap, and idempotence."""
    rng = random.Random(0x5EEDCAFE)
    widths = (0, 1, 2, 3, 4, 7, 16, 32, 64, 256)

    for _ in range(1000):
        parts = [rng.choice(_FRAGMENTS) for _ in range(rng.randint(0, 10))]
        text = "".join(parts)
        width = rng.choice(widths)
        cfg = config.Config(
            require_permit=False,
            strip_ansi=True,
            max_output_lines=_DEFAULT_CFG.max_output_lines,
            max_line_width=width,
            preserve_errors=True,
            mask_patterns=_DEFAULT_CFG.mask_patterns,
            quiet_rules=_DEFAULT_CFG.quiet_rules,
        )
        instance = muter.compose(cfg)
        out = instance.apply(text)

        assert muter._ANSI_RE.search(out) is None, f"escape survived: {out!r}"
        for pattern in _MASK_PATTERNS:
            assert pattern.search(out) is None, f"secret survived for {pattern.pattern}: {out!r}"
        encoded = out.encode("utf-8")
        assert encoded.decode("utf-8") == out
        if width > 0:
            assert len(encoded) <= width
        assert instance.apply(out) == out


def test_flag_parser_rejects_three_dash_empty_and_int64_overflow() -> None:
    """Reject malformed dash syntax and out-of-range int64 values like Go flag."""
    for argv in (
        ["---raw", "--", "echo"],
        ["---", "--", "echo"],
        ["--=1", "--", "echo"],
        ["-=1", "--", "echo"],
        ["--max-lines=9223372036854775808", "--", "echo"],
        ["--max-lines=-9223372036854775809", "--", "echo"],
    ):
        with pytest.raises(engine._FlagError):
            engine._parse_flags(
                argv,
                bool_flags={"raw", "pipe-errors"},
                int_flags={"max-lines", "max-width", "timeout"},
            )

    # Exact int64 boundaries remain accepted identically to Go 64-bit flag.Int.
    flags, rest = engine._parse_flags(
        [
            "--max-lines=9223372036854775807",
            "--timeout=-9223372036854775808",
            "--",
            "echo",
        ],
        bool_flags={"raw", "pipe-errors"},
        int_flags={"max-lines", "max-width", "timeout"},
    )
    assert flags["max-lines"] == 9223372036854775807
    assert flags["timeout"] == -9223372036854775808
    assert rest == ["echo"]


def test_flag_parser_fuzz_properties_across_500_vectors() -> None:
    """Assert panic-freedom and -- barrier preservation across fuzzed argv slices."""
    rng = random.Random(0xF1A6C0DE)
    tokens = (
        "--raw",
        "-raw=true",
        "--raw=false",
        "--raw=invalid",
        "---raw",
        "--pipe-errors=0",
        "--max-lines",
        "--max-lines=12",
        "--max-lines=abc",
        "--max-lines=99999999999999999999999",
        "--max-width=64",
        "--timeout=5",
        "--unknown",
        "--=",
        "-",
        "--",
        "---",
        "cmd",
        "arg1",
    )
    bool_flags = {"raw", "pipe-errors"}
    int_flags = {"max-lines", "max-width", "timeout"}

    for _ in range(500):
        argv = [rng.choice(tokens) for _ in range(rng.randint(0, 8))]
        try:
            _flags, _rest = engine._parse_flags(
                argv, bool_flags=bool_flags, int_flags=int_flags
            )
        except engine._FlagError:
            pass

        # Anything after "--" is always preserved verbatim.
        flags, rest = engine._parse_flags(
            ["--raw", "--max-lines=7", "--", *argv],
            bool_flags=bool_flags,
            int_flags=int_flags,
        )
        assert flags["raw"] is True
        assert flags["max-lines"] == 7
        assert rest == argv
