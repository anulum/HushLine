// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — native Go fuzz targets for the muter

package muter

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/anulum/HushLine/pkg/hushline/config"
)

func FuzzMuterApply(f *testing.F) {
	seeds := []struct {
		input string
		width int
	}{
		{"", 0},
		{"plain text line", 64},
		{"\x1b[31mred\x1b[0m", 64},
		{"\x1b[\x1b[0m31mred\x1b[0m", 64},
		{"\x1b[\x1b[\x1b[0m0m31mred\x1b[0m", 64},
		{"sk-abcdefghij\x1b[\x1b[0m0mklmnopqrstuvwxyz", 128},
		{"sk-abcdefghij\x1b[\x1b[\x1b[0m0m0mklmnopqrstuvwxyz", 128},
		{"AKIA01234567\x1b]0;title\x0789ABCDEF", 64},
		{"ASIA01234567\x1bP1$r\x1b\\89ABCDEF", 64},
		{"sk-proj-abc123_def456_ghi7890", 16},
		{"sk-ant-api03-abcdefghijklmnopqrstuvwx", 12},
		{"ghp_" + strings.Repeat("a", 36), 24},
		{"github_pat_" + strings.Repeat("B", 22), 24},
		{"glpat-" + strings.Repeat("c", 20), 24},
		{"aéb🔐🚀秘密", 1},
		{"aéb🔐🚀秘密", 2},
		{"aéb🔐🚀秘密", 5},
		{"keep\x1b", 10},
		{"\x1b\na\x1b\nb", 32},
		{"line1\n\nline2", 32},
		{"\xff\xfe\x1b[31mbadutf8", 8},
	}
	for _, s := range seeds {
		f.Add(s.input, s.width)
	}

	baseCfg := config.DefaultProfile()
	f.Fuzz(func(t *testing.T, input string, rawWidth int) {
		width := 0
		if rawWidth > 0 {
			width = rawWidth % 512
			if width == 0 {
				width = 1
			}
		}
		cfg := baseCfg
		cfg.MaxLineWidth = width
		instance, err := Compose(cfg)
		if err != nil {
			t.Fatalf("Compose(default) failed: %v", err)
		}

		out := instance.Apply(input)

		// Property 1: no complete ECMA-48 escape sequence survives strip_ansi.
		if ansiRe.MatchString(out) {
			t.Fatalf("complete ECMA-48 escape survived in output %q (input=%q width=%d)", out, input, width)
		}

		// Property 2: no default mask pattern matches output.
		for _, rule := range instance.maskRules {
			if rule.Pattern.MatchString(out) {
				t.Fatalf("masked secret survived in output %q for pattern %q (input=%q width=%d)", out, rule.Pattern.String(), input, width)
			}
		}

		// Property 3: valid UTF-8 inputs stay valid UTF-8 after shaping & truncation.
		if utf8.ValidString(input) && !utf8.ValidString(out) {
			t.Fatalf("valid UTF-8 input became invalid UTF-8: input=%q width=%d out=%q", input, width, out)
		}

		// Property 4: positive line width ceiling is strictly honoured in UTF-8 bytes.
		if width > 0 && len(out) > width {
			t.Fatalf("output exceeded max line width: len=%d > width=%d (out=%q)", len(out), width, out)
		}

		// Property 5: shaping is idempotent.
		if twice := instance.Apply(out); twice != out {
			t.Fatalf("Apply is not idempotent: first=%q second=%q (input=%q width=%d)", out, twice, input, width)
		}
	})
}

func FuzzTruncateUTF8(f *testing.F) {
	for _, seed := range []struct {
		input string
		width int
	}{
		{"", 0},
		{"aéb", 1},
		{"aéb", 2},
		{"aéb", 3},
		{"🔐🚀秘密", 3},
		{"🔐🚀秘密", 4},
		{"🔐🚀秘密", 7},
		{"ascii", -5},
	} {
		f.Add(seed.input, seed.width)
	}

	f.Fuzz(func(t *testing.T, input string, rawWidth int) {
		if !utf8.ValidString(input) {
			return
		}
		width := rawWidth
		if width > 4096 {
			width = width % 4096
		}
		out := truncate(input, width)

		if !utf8.ValidString(out) {
			t.Fatalf("truncate produced invalid UTF-8: input=%q width=%d out=%q", input, width, out)
		}
		if width > 0 && len(out) > width {
			t.Fatalf("truncate exceeded width: len=%d > width=%d", len(out), width)
		}
		if !strings.HasPrefix(input, out) {
			t.Fatalf("truncate output %q is not a prefix of %q", out, input)
		}
		if width > 0 && len(out) < len(input) {
			_, nextSize := utf8.DecodeRuneInString(input[len(out):])
			if len(out)+nextSize <= width {
				t.Fatalf("truncate stopped early: len=%d nextRune=%d width=%d", len(out), nextSize, width)
			}
		}
	})
}
