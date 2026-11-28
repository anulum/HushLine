// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — native Go fuzz targets for the CLI flag parser

package engine

import (
	"errors"
	"strings"
	"testing"
)

func splitNullArgv(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "\x00")
	if len(parts) > 64 {
		parts = parts[:64]
	}
	return parts
}

func FuzzParseMuteOptions(f *testing.F) {
	seeds := []string{
		"",
		"--\x00echo\x00hi",
		"--raw\x00--\x00printf\x00ok",
		"--pipe-errors=false\x00--max-lines=10\x00--max-width=80\x00--timeout=5\x00--\x00cmd\x00--raw",
		"---raw\x00--\x00echo",
		"--max-lines=99999999999999999999999999\x00--\x00echo",
		"--max-lines\x00abc\x00--\x00echo",
		"--raw=maybe\x00--\x00echo",
		"--timeout",
		"--=\x00echo",
		"-\x00arg",
		"--",
		"---\x00echo",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		argv := splitNullArgv(raw)
		opts, err := parseMuteOptions(argv)
		if err == nil {
			// When parsing succeeds, the parsed command cannot disappear behind an empty argv.
			if len(argv) == 0 {
				t.Fatalf("parseMuteOptions succeeded on empty argv: %+v", opts)
			}
		}

		// Barrier invariant: anything after "--" is preserved verbatim and never parsed as a hushline flag.
		barrier := append([]string{"--raw=true", "--max-lines=42", "--"}, argv...)
		bOpts, bErr := parseMuteOptions(barrier)
		if len(argv) == 0 {
			if !errors.Is(bErr, errMissingCommand) {
				t.Fatalf("barrier with empty command: err=%v, want errMissingCommand", bErr)
			}
			return
		}
		expected := argv
		if len(expected) > 0 && expected[0] == "--" {
			expected = expected[1:]
		}
		if len(expected) == 0 {
			if !errors.Is(bErr, errMissingCommand) {
				t.Fatalf("double barrier with empty command: err=%v, want errMissingCommand", bErr)
			}
			return
		}
		if bErr != nil {
			t.Fatalf("barrier parse failed unexpectedly on %q: %v", expected, bErr)
		}
		if !bOpts.keepRaw || bOpts.maxLines != 42 {
			t.Fatalf("barrier options drifted: %+v", bOpts)
		}
		if bOpts.command != expected[0] || len(bOpts.commandArgs) != len(expected)-1 {
			t.Fatalf("barrier command mismatch: got (%q, %q), want %q", bOpts.command, bOpts.commandArgs, expected)
		}
	})
}

func FuzzParseManifestInitOptions(f *testing.F) {
	seeds := []string{
		"",
		"--global",
		"--local",
		"--global\x00--local",
		"--global=false\x00--local=true",
		"---global",
		"--bad-flag",
		"--=",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		argv := splitNullArgv(raw)
		_, _, _ = parseManifestInitOptions(argv)
	})
}

func TestParseFlagsRejectsThreeDashAndOverflow(t *testing.T) {
	for _, argv := range [][]string{
		{"---raw", "--", "echo"},
		{"---", "--", "echo"},
		{"--=1", "--", "echo"},
		{"--max-lines=99999999999999999999999999", "--", "echo"},
		{"--max-lines=-99999999999999999999999999", "--", "echo"},
	} {
		if _, err := parseMuteOptions(argv); err == nil {
			t.Fatalf("parseMuteOptions(%q) succeeded, want error", argv)
		}
	}
	if _, _, err := parseManifestInitOptions([]string{"---global"}); err == nil {
		t.Fatalf("parseManifestInitOptions(---global) succeeded, want error")
	}
}
