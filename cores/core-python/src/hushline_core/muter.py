# SPDX-License-Identifier: AGPL-3.0-or-later
# Commercial license available
# © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
# © Code 2020–2026 Miroslav Šotek. All rights reserved.
# ORCID: 0009-0009-3560-0851
# Contact: www.anulum.li | protoscience@anulum.li
# HUSHLINE — muter support utilities

"""Line shaping: ANSI stripping, secret redaction, and silence rewrites.

Rules run in the same order as the Go core: fixed-point ECMA-48 ANSI escape
removal first (when enabled), then each mask pattern replaced with ``***``,
then the configured silence rules, followed by a post-rewrite ANSI fixed-point
sweep (and secret re-mask if any escape was reassembled). Finally, if a
positive line width is set, the line is truncated to at most that many UTF-8
bytes on a rune boundary.
"""

from __future__ import annotations

import re
from dataclasses import dataclass

from hushline_core.config import Config

_ANSI_RE = re.compile(
    r"\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[PX^_][^\x1b]*\x1b\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\x60-~])"
)
_MASK_REPLACEMENT = "***"


class MuterError(Exception):
    """Raised when a configured pattern is not a valid regular expression."""


@dataclass(frozen=True)
class _Rule:
    name: str
    pattern: re.Pattern[str]
    replacement: str


def _strip_ansi_fixed_point(text: str) -> str:
    """Strip ECMA-48 escape sequences repeatedly until no more match."""
    out = text
    while "\x1b" in out:
        nxt = _ANSI_RE.sub("", out)
        if nxt == out:
            break
        out = nxt
    return out


def _apply_rules(text: str, rules: list[_Rule]) -> str:
    out = text
    for rule in rules:
        out = rule.pattern.sub(rule.replacement, out)
    return out


class Muter:
    """Applies the composed rule chain to a single line of text."""

    def __init__(
        self,
        mask_rules: list[_Rule],
        quiet_rules: list[_Rule],
        *,
        strip_ansi: bool,
        max_line_width: int,
    ) -> None:
        self._mask_rules = mask_rules
        self._quiet_rules = quiet_rules
        self._strip_ansi = strip_ansi
        self._max_line_width = max_line_width

    def apply(self, text: str) -> str:
        """Shape one line through ANSI stripping, redaction, silence, and width bounds."""
        out = text
        if self._strip_ansi:
            out = _strip_ansi_fixed_point(out)
        out = _apply_rules(out, self._mask_rules)
        out = _apply_rules(out, self._quiet_rules)
        if self._strip_ansi and "\x1b" in out:
            cleaned = _strip_ansi_fixed_point(out)
            if cleaned != out:
                out = _apply_rules(cleaned, self._mask_rules)
        if self._max_line_width > 0:
            out = _truncate(out, self._max_line_width)
        return out


def compose(cfg: Config) -> Muter:
    """Build a :class:`Muter` from a resolved profile.

    Raises :class:`MuterError` if any mask or silence pattern fails to compile,
    mirroring the Go core's refusal to run with an invalid profile.
    """
    mask_rules: list[_Rule] = []
    for pattern in cfg.mask_patterns:
        mask_rules.append(
            _Rule(
                name="redact",
                pattern=_compile(pattern, "invalid redact pattern"),
                replacement=_MASK_REPLACEMENT,
            )
        )

    quiet_rules: list[_Rule] = []
    for rule in cfg.quiet_rules:
        quiet_rules.append(
            _Rule(
                name=rule.name,
                pattern=_compile(rule.pattern, "invalid silence pattern"),
                replacement=rule.replacement,
            )
        )

    return Muter(
        mask_rules,
        quiet_rules,
        strip_ansi=cfg.strip_ansi,
        max_line_width=cfg.max_line_width,
    )


def _compile(pattern: str, label: str) -> re.Pattern[str]:
    try:
        return re.compile(pattern)
    except re.error as exc:
        raise MuterError(f"{label} {pattern!r}: {exc}") from exc


def _truncate(text: str, max_bytes: int) -> str:
    """Truncate ``text`` to at most ``max_bytes`` UTF-8 bytes on a rune boundary."""
    encoded = text.encode("utf-8")
    if len(encoded) <= max_bytes:
        return text
    end = max_bytes
    while end > 0 and (encoded[end] & 0xC0) == 0x80:
        end -= 1
    return encoded[:end].decode("utf-8")
