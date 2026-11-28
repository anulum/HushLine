// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — Rust core property-fuzz tests mirroring Go native fuzz targets

use regex::Regex;

use hushline::config;
use hushline::engine::{self, FlagValue};
use hushline::muter;

struct XorShift64(u64);

impl XorShift64 {
    fn next(&mut self) -> u64 {
        let mut x = self.0;
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        self.0 = x;
        x
    }

    fn pick<'a, T>(&mut self, items: &'a [T]) -> &'a T {
        let idx = (self.next() as usize) % items.len();
        &items[idx]
    }
}

#[test]
fn muter_fuzz_properties_across_1000_adversarial_inputs() {
    let default_cfg = config::default_profile();
    let ansi_re = Regex::new(
        "\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|[PX^_][^\x1b]*\x1b\\\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\\\x60-~])",
    )
    .expect("valid ANSI regex");
    let mask_res: Vec<Regex> = default_cfg
        .mask_patterns
        .iter()
        .map(|p| Regex::new(p).expect("valid default mask regex"))
        .collect();

    let ghp = format!("ghp_{}", "a".repeat(36));
    let gh_pat = format!("github_pat_{}", "B".repeat(22));
    let glpat = format!("glpat-{}", "c".repeat(20));
    let fragments: Vec<&str> = vec![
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
        &ghp,
        &gh_pat,
        &glpat,
        "aéb",
        "🔐🚀",
        "秘密",
        "\n",
        "\n\n",
    ];
    let widths: [i64; 10] = [0, 1, 2, 3, 4, 7, 16, 32, 64, 256];
    let mut rng = XorShift64(0x5EED_CAFE_u64);

    for _ in 0..1000 {
        let count = (rng.next() % 11) as usize;
        let mut input = String::new();
        for _ in 0..count {
            input.push_str(rng.pick(&fragments));
        }
        let width = *rng.pick(&widths);
        let mut cfg = default_cfg.clone();
        cfg.max_line_width = width;
        let instance = muter::compose(&cfg).expect("compose default profile");
        let out = instance.apply(&input);

        assert!(!ansi_re.is_match(&out), "escape survived: {:?}", out);
        for re in &mask_res {
            assert!(
                !re.is_match(&out),
                "secret survived for {}: {:?}",
                re.as_str(),
                out
            );
        }
        if width > 0 {
            assert!(
                out.len() <= width as usize,
                "exceeded width {}: {:?}",
                width,
                out
            );
        }
        assert_eq!(instance.apply(&out), out, "Apply must be idempotent");
    }
}

#[test]
fn flag_parser_rejects_three_dash_empty_and_int64_overflow() {
    let bools = ["raw", "pipe-errors"];
    let ints = ["max-lines", "max-width", "timeout"];

    for raw in [
        vec!["---raw", "--", "echo"],
        vec!["---", "--", "echo"],
        vec!["--=1", "--", "echo"],
        vec!["-=1", "--", "echo"],
        vec!["--max-lines=9223372036854775808", "--", "echo"],
        vec!["--max-lines=-9223372036854775809", "--", "echo"],
    ] {
        let args: Vec<String> = raw.into_iter().map(str::to_string).collect();
        assert!(
            engine::parse_flags(&args, &bools, &ints).is_err(),
            "expected error for {:?}",
            args
        );
    }

    let ok_args: Vec<String> = vec![
        "--max-lines=9223372036854775807",
        "--timeout=-9223372036854775808",
        "--",
        "echo",
    ]
    .into_iter()
    .map(str::to_string)
    .collect();
    let (flags, rest) = engine::parse_flags(&ok_args, &bools, &ints).expect("valid int64 bounds");
    assert_eq!(flags.get("max-lines"), Some(&FlagValue::Int(i64::MAX)));
    assert_eq!(flags.get("timeout"), Some(&FlagValue::Int(i64::MIN)));
    assert_eq!(rest, vec!["echo".to_string()]);
}

#[test]
fn flag_parser_fuzz_properties_across_500_vectors() {
    let bools = ["raw", "pipe-errors"];
    let ints = ["max-lines", "max-width", "timeout"];
    let tokens = [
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
    ];
    let mut rng = XorShift64(0xF1A6_C0DE_u64);

    for _ in 0..500 {
        let count = (rng.next() % 9) as usize;
        let mut argv = Vec::with_capacity(count);
        for _ in 0..count {
            argv.push((*rng.pick(&tokens)).to_string());
        }
        let _ = engine::parse_flags(&argv, &bools, &ints);

        let mut barrier = vec![
            "--raw".to_string(),
            "--max-lines=7".to_string(),
            "--".to_string(),
        ];
        barrier.extend(argv.iter().cloned());
        let (flags, rest) = engine::parse_flags(&barrier, &bools, &ints).expect("barrier parse");
        assert_eq!(flags.get("raw"), Some(&FlagValue::Bool(true)));
        assert_eq!(flags.get("max-lines"), Some(&FlagValue::Int(7)));
        assert_eq!(rest, argv);
    }
}
