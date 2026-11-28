// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — muter support utilities

// Line shaping: ANSI stripping, secret redaction, and silence rewrites.
// Rules run in the same order as the Go core: fixed-point ECMA-48 ANSI removal
// first (when enabled), then each mask pattern replaced with "***", then the
// configured silence rules, followed by a post-rewrite ANSI sweep (and secret
// re-mask if any escape was reassembled). Finally, a positive line width
// truncates the line to at most that many UTF-8 bytes on a rune boundary.

import { Config } from "./config";

const ANSI_PATTERN =
  "\\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\\x07\\x1b]*(?:\\x07|\\x1b\\\\)|[PX^_][^\\x1b]*\\x1b\\\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\\\\x60-~])";
const MASK_REPLACEMENT = "***";

interface Rule {
  pattern: RegExp;
  replacement: string;
}

export class MuterError extends Error {}

export class Muter {
  private readonly stripAnsi: boolean;
  private readonly ansiRe: RegExp;
  private readonly maskRules: Rule[];
  private readonly quietRules: Rule[];
  private readonly maxLineWidth: number;

  constructor(maskRules: Rule[], quietRules: Rule[], stripAnsi: boolean, maxLineWidth: number) {
    this.stripAnsi = stripAnsi;
    this.ansiRe = new RegExp(ANSI_PATTERN, "g");
    this.maskRules = maskRules;
    this.quietRules = quietRules;
    this.maxLineWidth = maxLineWidth;
  }

  private stripAnsiFixedPoint(line: string): string {
    let out = line;
    while (out.includes("\x1b")) {
      const next = out.replace(this.ansiRe, "");
      if (next === out) {
        break;
      }
      out = next;
    }
    return out;
  }

  private static applyRules(line: string, rules: Rule[]): string {
    let out = line;
    for (const rule of rules) {
      out = out.replace(rule.pattern, rule.replacement);
    }
    return out;
  }

  apply(line: string): string {
    let out = this.stripAnsi ? this.stripAnsiFixedPoint(line) : line;
    out = Muter.applyRules(out, this.maskRules);
    out = Muter.applyRules(out, this.quietRules);
    if (this.stripAnsi && out.includes("\x1b")) {
      const cleaned = this.stripAnsiFixedPoint(out);
      if (cleaned !== out) {
        out = Muter.applyRules(cleaned, this.maskRules);
      }
    }
    if (this.maxLineWidth > 0) {
      out = truncateBytes(out, this.maxLineWidth);
    }
    return out;
  }
}

export function compose(cfg: Config): Muter {
  const maskRules: Rule[] = [];
  for (const pattern of cfg.maskPatterns) {
    maskRules.push({
      pattern: compile(pattern, "invalid redact pattern"),
      replacement: MASK_REPLACEMENT,
    });
  }

  const quietRules: Rule[] = [];
  for (const rule of cfg.quietRules) {
    quietRules.push({
      pattern: compile(rule.pattern, "invalid silence pattern"),
      replacement: rule.replacement,
    });
  }

  return new Muter(maskRules, quietRules, cfg.stripAnsi, cfg.maxLineWidth);
}

function compile(pattern: string, label: string): RegExp {
  try {
    return new RegExp(pattern, "g");
  } catch (error) {
    throw new MuterError(`${label} '${pattern}': ${(error as Error).message}`);
  }
}

// Truncate to at most maxBytes UTF-8 bytes, stepping back to a rune boundary so
// a cut inside a multi-byte character never yields a replacement char.
function truncateBytes(text: string, maxBytes: number): string {
  const buffer = Buffer.from(text, "utf8");
  if (buffer.length <= maxBytes) {
    return text;
  }
  let end = maxBytes;
  while (end > 0 && (buffer[end] & 0xc0) === 0x80) {
    end -= 1;
  }
  return buffer.subarray(0, end).toString("utf8");
}
