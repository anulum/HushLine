// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — muter support utilities

//! Line shaping: ANSI stripping, secret redaction, and silence rewrites.
//!
//! Rules run in the same order as the Go core: fixed-point ECMA-48 ANSI
//! removal first (when enabled), then each mask pattern replaced with `***`,
//! then the configured silence rules, followed by a post-rewrite ANSI sweep
//! (and secret re-mask if any escape was reassembled). Finally, a positive line
//! width truncates the line to at most that many UTF-8 bytes on a char boundary.

use regex::Regex;
use std::borrow::Cow;

use crate::config::Config;

const MASK_REPLACEMENT: &str = "***";

struct Rule {
    pattern: Regex,
    replacement: String,
}

/// Applies the composed rule chain to a single line of text.
pub struct Muter {
    strip_ansi: bool,
    ansi_re: Regex,
    mask_rules: Vec<Rule>,
    quiet_rules: Vec<Rule>,
    max_line_width: i64,
}

impl Muter {
    fn strip_ansi_fixed_point(&self, line: &str) -> String {
        let mut out = line.to_string();
        while out.contains('\x1b') {
            let next = self.ansi_re.replace_all(&out, "");
            if next == out {
                break;
            }
            out = next.into_owned();
        }
        out
    }

    fn apply_rules(line: &str, rules: &[Rule]) -> String {
        let mut out = line.to_string();
        for rule in rules {
            if let Cow::Owned(replaced) = rule.pattern.replace_all(&out, rule.replacement.as_str())
            {
                out = replaced;
            }
        }
        out
    }

    /// Shape one line through every rule, then truncate to the byte width.
    pub fn apply(&self, line: &str) -> String {
        let mut out = if self.strip_ansi {
            self.strip_ansi_fixed_point(line)
        } else {
            line.to_string()
        };
        out = Self::apply_rules(&out, &self.mask_rules);
        out = Self::apply_rules(&out, &self.quiet_rules);
        if self.strip_ansi && out.contains('\x1b') {
            let cleaned = self.strip_ansi_fixed_point(&out);
            if cleaned != out {
                out = Self::apply_rules(&cleaned, &self.mask_rules);
            }
        }
        if self.max_line_width > 0 {
            out = truncate(&out, self.max_line_width as usize);
        }
        out
    }
}

/// Build a [`Muter`] from a resolved profile.
///
/// Returns an error if any mask or silence pattern fails to compile, mirroring
/// the Go core's refusal to run with an invalid profile.
pub fn compose(cfg: &Config) -> Result<Muter, String> {
    let mut mask_rules: Vec<Rule> = Vec::with_capacity(cfg.mask_patterns.len());
    for pattern in &cfg.mask_patterns {
        mask_rules.push(Rule {
            pattern: compile(pattern, "invalid redact pattern")?,
            replacement: MASK_REPLACEMENT.to_string(),
        });
    }

    let mut quiet_rules: Vec<Rule> = Vec::with_capacity(cfg.quiet_rules.len());
    for rule in &cfg.quiet_rules {
        quiet_rules.push(Rule {
            pattern: compile(&rule.pattern, "invalid silence pattern")?,
            replacement: rule.replacement.clone(),
        });
    }

    Ok(Muter {
        strip_ansi: cfg.strip_ansi,
        ansi_re: ansi_regex(),
        mask_rules,
        quiet_rules,
        max_line_width: cfg.max_line_width,
    })
}

fn ansi_regex() -> Regex {
    Regex::new(
        r"\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[PX^_][^\x1b]*\x1b\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\x60-~])",
    )
    .expect("static ANSI pattern is valid")
}

fn compile(pattern: &str, label: &str) -> Result<Regex, String> {
    Regex::new(pattern).map_err(|e| format!("{} {:?}: {}", label, pattern, e))
}

/// Truncate `text` to at most `max_bytes` UTF-8 bytes on a char boundary.
fn truncate(text: &str, max_bytes: usize) -> String {
    if text.len() <= max_bytes {
        return text.to_string();
    }
    let mut end = max_bytes;
    while end > 0 && !text.is_char_boundary(end) {
        end -= 1;
    }
    text[..end].to_string()
}
