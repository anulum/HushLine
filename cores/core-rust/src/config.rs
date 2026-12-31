// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — profile config module

//! Profile configuration: defaults, strict JSON parsing, monotonic local merge,
//! and user-scoped permit storage matching the Go reference core.

use serde::{Deserialize, Serialize};
use std::ffi::OsString;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

/// A named regex rewrite applied to each output line.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct QuietRule {
    pub name: String,
    pub pattern: String,
    pub replacement: String,
}

/// Resolved muting profile.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Config {
    pub max_output_lines: i64,
    pub max_line_width: i64,
    pub strip_ansi: bool,
    pub preserve_errors: bool,
    pub require_permit: bool,
    pub mask_patterns: Vec<String>,
    pub quiet_rules: Vec<QuietRule>,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct RulePatch {
    name: Option<String>,
    pattern: Option<String>,
    replacement: Option<String>,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct ProfilePatch {
    max_lines: Option<i64>,
    line_width: Option<i64>,
    strip_ansi: Option<bool>,
    preserve_errors: Option<bool>,
    require_permit: Option<bool>,
    mask_patterns: Option<Vec<String>>,
    silence_rules: Option<Vec<RulePatch>>,
}

#[derive(Serialize)]
struct RuleWire {
    name: String,
    pattern: String,
    replacement: String,
}

#[derive(Serialize)]
struct ProfileWire {
    max_lines: i64,
    line_width: i64,
    strip_ansi: bool,
    preserve_errors: bool,
    require_permit: bool,
    mask_patterns: Vec<String>,
    silence_rules: Vec<RuleWire>,
}

/// Return the built-in default profile (identical to the Go core).
pub fn default_profile() -> Config {
    Config {
        max_output_lines: 2000,
        max_line_width: 0,
        strip_ansi: true,
        preserve_errors: true,
        require_permit: false,
        mask_patterns: vec![
            r"(?:AKIA|ASIA)[0-9A-Z]{16}".to_string(),
            r"sk-[a-zA-Z0-9_-]{20,}".to_string(),
            r"gh[pousr]_[A-Za-z0-9]{36,}".to_string(),
            r"github_pat_[A-Za-z0-9_]{22,}".to_string(),
            r"glpat-[A-Za-z0-9_-]{20,}".to_string(),
        ],
        quiet_rules: vec![
            QuietRule {
                name: "ci-trim".to_string(),
                pattern: r"\n+".to_string(),
                replacement: " ".to_string(),
            },
            QuietRule {
                name: "collapse-space".to_string(),
                pattern: r"[ \t]{2,}".to_string(),
                replacement: " ".to_string(),
            },
        ],
    }
}

fn apply_patch(base: &mut Config, patch: ProfilePatch, untrusted_local: bool) {
    if let Some(value) = patch.max_lines {
        if value > 0 && (!untrusted_local || value < base.max_output_lines) {
            base.max_output_lines = value;
        }
    }
    if let Some(value) = patch.line_width {
        if value >= 0
            && (!untrusted_local
                || (value > 0 && (base.max_line_width == 0 || value < base.max_line_width)))
        {
            base.max_line_width = value;
        }
    }
    if let Some(value) = patch.strip_ansi {
        if !untrusted_local || value {
            base.strip_ansi = value;
        }
    }
    if let Some(value) = patch.preserve_errors {
        if !untrusted_local || value {
            base.preserve_errors = value;
        }
    }
    if let Some(value) = patch.require_permit {
        if !untrusted_local || value {
            base.require_permit = value;
        }
    }
    if let Some(masks) = patch.mask_patterns {
        if !masks.is_empty() {
            base.mask_patterns.extend(masks);
        }
    }
    if let Some(rules) = patch.silence_rules {
        if !rules.is_empty() {
            base.quiet_rules
                .extend(rules.into_iter().map(|r| QuietRule {
                    name: r.name.unwrap_or_default(),
                    pattern: r.pattern.unwrap_or_default(),
                    replacement: r.replacement.unwrap_or_default(),
                }));
        }
    }
}

/// Load the effective profile: defaults -> global -> local (monotonic).
pub fn load_profile(cwd: &Path) -> Result<Config, String> {
    let mut cfg = default_profile();
    let mut layers: Vec<(PathBuf, bool)> = Vec::new();
    if let Some(global) = global_profile_path() {
        layers.push((global, false));
    }
    layers.push((local_profile_path(cwd), true));

    for (path, untrusted_local) in layers {
        if !path.exists() {
            continue;
        }
        let text = fs::read_to_string(&path)
            .map_err(|e| format!("failed reading config {:?}: {}", path, e))?;
        let patch: ProfilePatch = serde_json::from_str(&text)
            .map_err(|e| format!("failed reading config {:?}: {}", path, e))?;
        apply_patch(&mut cfg, patch, untrusted_local);
    }
    Ok(cfg)
}

/// Write the default profile to `path` with restrictive permissions.
pub fn write_profile(path: &Path) -> io::Result<()> {
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
        set_mode(parent, 0o700);
    }
    let cfg = default_profile();
    let wire = ProfileWire {
        max_lines: cfg.max_output_lines,
        line_width: cfg.max_line_width,
        strip_ansi: cfg.strip_ansi,
        preserve_errors: cfg.preserve_errors,
        require_permit: cfg.require_permit,
        mask_patterns: cfg.mask_patterns,
        silence_rules: cfg
            .quiet_rules
            .into_iter()
            .map(|r| RuleWire {
                name: r.name,
                pattern: r.pattern,
                replacement: r.replacement,
            })
            .collect(),
    };
    let mut blob = serde_json::to_string_pretty(&wire).map_err(io::Error::other)?;
    blob.push('\n');
    fs::write(path, blob)?;
    set_mode(path, 0o600);
    Ok(())
}

fn config_base_dir() -> Option<PathBuf> {
    if cfg!(windows) {
        std::env::var_os("AppData")
            .filter(|v| !v.is_empty())
            .map(PathBuf::from)
    } else if cfg!(target_os = "macos") {
        std::env::var_os("HOME")
            .filter(|v| !v.is_empty())
            .map(|h| PathBuf::from(h).join("Library/Application Support"))
    } else if let Some(xdg) = std::env::var_os("XDG_CONFIG_HOME").filter(|v| !v.is_empty()) {
        Some(PathBuf::from(xdg))
    } else {
        std::env::var_os("HOME")
            .filter(|v| !v.is_empty())
            .map(|h| PathBuf::from(h).join(".config"))
    }
}

/// Global profile path, or `None` when no config directory can be resolved.
pub fn global_profile_path() -> Option<PathBuf> {
    config_base_dir().map(|base| base.join("hushline").join("profile.json"))
}

/// Local profile path relative to the working directory.
pub fn local_profile_path(cwd: &Path) -> PathBuf {
    cwd.join(".hushline").join("profile.json")
}

fn canonical_permit_target(cwd: &Path) -> Option<String> {
    let raw = cwd.to_string_lossy();
    if raw.trim().is_empty() {
        return None;
    }
    let abs = if cwd.is_absolute() {
        cwd.to_path_buf()
    } else {
        std::env::current_dir().ok()?.join(cwd)
    };
    if let Ok(resolved) = fs::canonicalize(&abs) {
        return Some(resolved.to_string_lossy().into_owned());
    }
    let mut current = abs.as_path();
    let mut tail: Vec<OsString> = Vec::new();
    while let Some(parent) = current.parent() {
        if let Some(name) = current.file_name() {
            tail.push(name.to_os_string());
        }
        current = parent;
        if let Ok(mut resolved) = fs::canonicalize(current) {
            for part in tail.into_iter().rev() {
                resolved.push(part);
            }
            return Some(resolved.to_string_lossy().into_owned());
        }
    }
    Some(abs.to_string_lossy().into_owned())
}

/// Return the lowercase hexadecimal SHA-256 digest of `data`.
pub fn sha256_hex(data: &[u8]) -> String {
    const K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4,
        0xab1c5ed5, 0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe,
        0x9bdc06a7, 0xc19bf174, 0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f,
        0x4a7484aa, 0x5cb0a9dc, 0x76f988da, 0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
        0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967, 0x27b70a85, 0x2e1b2138, 0x4d2c6dfc,
        0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85, 0xa2bfe8a1, 0xa81a664b,
        0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070, 0x19a4c116,
        0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7,
        0xc67178f2,
    ];
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];

    let bit_len = (data.len() as u64).wrapping_mul(8);
    let mut msg = Vec::with_capacity((data.len() + 9).div_ceil(64) * 64);
    msg.extend_from_slice(data);
    msg.push(0x80);
    while msg.len() % 64 != 56 {
        msg.push(0);
    }
    msg.extend_from_slice(&bit_len.to_be_bytes());

    for chunk in msg.as_chunks::<64>().0 {
        let mut w = [0u32; 64];
        for i in 0..16 {
            w[i] = u32::from_be_bytes([
                chunk[4 * i],
                chunk[4 * i + 1],
                chunk[4 * i + 2],
                chunk[4 * i + 3],
            ]);
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16]
                .wrapping_add(s0)
                .wrapping_add(w[i - 7])
                .wrapping_add(s1);
        }

        let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh] = h;
        for i in 0..64 {
            let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
            let ch = (e & f) ^ ((!e) & g);
            let temp1 = hh
                .wrapping_add(s1)
                .wrapping_add(ch)
                .wrapping_add(K[i])
                .wrapping_add(w[i]);
            let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
            let maj = (a & b) ^ (a & c) ^ (b & c);
            let temp2 = s0.wrapping_add(maj);

            hh = g;
            g = f;
            f = e;
            e = d.wrapping_add(temp1);
            d = c;
            c = b;
            b = a;
            a = temp1.wrapping_add(temp2);
        }

        h[0] = h[0].wrapping_add(a);
        h[1] = h[1].wrapping_add(b);
        h[2] = h[2].wrapping_add(c);
        h[3] = h[3].wrapping_add(d);
        h[4] = h[4].wrapping_add(e);
        h[5] = h[5].wrapping_add(f);
        h[6] = h[6].wrapping_add(g);
        h[7] = h[7].wrapping_add(hh);
    }

    let mut out = String::with_capacity(64);
    for word in h {
        use std::fmt::Write;
        let _ = write!(&mut out, "{:08x}", word);
    }
    out
}

/// User-scoped permit marker path for `cwd`, or `None` if unavailable.
pub fn permit_marker_path(cwd: &Path) -> Option<PathBuf> {
    let base = config_base_dir()?;
    let canonical = canonical_permit_target(cwd)?;
    let digest = sha256_hex(canonical.as_bytes());
    Some(
        base.join("hushline")
            .join("permits")
            .join(format!("{}.permit", digest)),
    )
}

/// Whether the working directory carries a permit marker in the user's permit store.
pub fn is_permitted(cwd: &Path) -> bool {
    permit_marker_path(cwd).is_some_and(|p| p.exists())
}

/// Create the permit marker for the working directory in the user's permit store.
pub fn mark_permitted(cwd: &Path) -> io::Result<()> {
    let marker = permit_marker_path(cwd)
        .ok_or_else(|| io::Error::other("could not resolve permit store path"))?;
    if let Some(parent) = marker.parent() {
        fs::create_dir_all(parent)?;
        set_mode(parent, 0o700);
    }
    fs::write(&marker, "ok\n")?;
    set_mode(&marker, 0o600);
    Ok(())
}

#[cfg(unix)]
fn set_mode(path: &Path, mode: u32) {
    use std::os::unix::fs::PermissionsExt;
    let _ = fs::set_permissions(path, fs::Permissions::from_mode(mode));
}

#[cfg(not(unix))]
fn set_mode(_path: &Path, _mode: u32) {}
