// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — Node core property-fuzz tests mirroring Go native fuzz targets

import test from "node:test";
import assert from "node:assert/strict";

import * as config from "../src/config";
import * as muter from "../src/muter";
import { FlagError, parseFlags } from "../src/engine";

const ANSI_RE =
  /\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[PX^_][^\x1b]*\x1b\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\x60-~])/;

class XorShift32 {
  private state: number;

  constructor(seed: number) {
    this.state = seed >>> 0;
  }

  next(): number {
    let x = this.state;
    x ^= (x << 13) >>> 0;
    x ^= x >>> 17;
    x ^= (x << 5) >>> 0;
    this.state = x >>> 0;
    return this.state;
  }

  pick<T>(items: readonly T[]): T {
    return items[this.next() % items.length];
  }
}

test("muter fuzz properties across 1000 adversarial inputs", () => {
  const defaultCfg = config.defaultProfile();
  const maskRes = defaultCfg.maskPatterns.map((p) => new RegExp(p));
  const fragments = [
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
    "ghp_" + "a".repeat(36),
    "github_pat_" + "B".repeat(22),
    "glpat-" + "c".repeat(20),
    "aéb",
    "🔐🚀",
    "秘密",
    "\n",
    "\n\n",
  ] as const;
  const widths = [0, 1, 2, 3, 4, 7, 16, 32, 64, 256] as const;
  const rng = new XorShift32(0x5eedcafe);

  for (let i = 0; i < 1000; i += 1) {
    const count = rng.next() % 11;
    let input = "";
    for (let j = 0; j < count; j += 1) {
      input += rng.pick(fragments);
    }
    const width = rng.pick(widths);
    const cfg: config.Config = { ...defaultCfg, maxLineWidth: width };
    const instance = muter.compose(cfg);
    const out = instance.apply(input);

    assert.equal(ANSI_RE.test(out), false, `escape survived: ${JSON.stringify(out)}`);
    for (const re of maskRes) {
      assert.equal(re.test(out), false, `secret survived for ${re.source}: ${JSON.stringify(out)}`);
    }
    const utf8Bytes = Buffer.from(out, "utf8");
    assert.equal(utf8Bytes.toString("utf8"), out, "output must stay valid UTF-8");
    if (width > 0) {
      assert.ok(utf8Bytes.length <= width, `exceeded width ${width}: ${utf8Bytes.length}`);
    }
    assert.equal(instance.apply(out), out, "apply must be idempotent");
  }
});

test("flag parser rejects three-dash, empty flag name, and int64 overflow", () => {
  const bools = ["raw", "pipe-errors"];
  const ints = ["max-lines", "max-width", "timeout"];

  for (const argv of [
    ["---raw", "--", "echo"],
    ["---", "--", "echo"],
    ["--=1", "--", "echo"],
    ["-=1", "--", "echo"],
    ["--max-lines=9223372036854775808", "--", "echo"],
    ["--max-lines=-9223372036854775809", "--", "echo"],
  ]) {
    assert.throws(() => parseFlags(argv, bools, ints), FlagError);
  }

  const [flags, rest] = parseFlags(
    ["--max-lines=2147483647", "--timeout=-100", "--", "echo"],
    bools,
    ints,
  );
  assert.equal(flags.get("max-lines"), 2147483647);
  assert.equal(flags.get("timeout"), -100);
  assert.deepEqual(rest, ["echo"]);
});

test("flag parser fuzz properties across 500 vectors", () => {
  const bools = ["raw", "pipe-errors"];
  const ints = ["max-lines", "max-width", "timeout"];
  const tokens = [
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
  ] as const;
  const rng = new XorShift32(0xf1a6c0de);

  for (let i = 0; i < 500; i += 1) {
    const count = rng.next() % 9;
    const argv: string[] = [];
    for (let j = 0; j < count; j += 1) {
      argv.push(rng.pick(tokens));
    }
    try {
      parseFlags(argv, bools, ints);
    } catch (error) {
      assert.ok(error instanceof FlagError);
    }

    const [flags, rest] = parseFlags(["--raw", "--max-lines=7", "--", ...argv], bools, ints);
    assert.equal(flags.get("raw"), true);
    assert.equal(flags.get("max-lines"), 7);
    assert.deepEqual(rest, argv);
  }
});
