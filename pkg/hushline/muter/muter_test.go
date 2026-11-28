// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — muter behaviour tests

package muter

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/anulum/HushLine/pkg/hushline/config"
)

func TestApplyRedactsSecretsStripsANSIAndTruncates(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.MaxLineWidth = 18
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}
	secret := "sk-" + "abcdefghijklmnopqrstuvwxyz"

	got := instance.Apply("\x1b[31mtoken " + secret + "\x1b[0m suffix")

	if strings.Contains(got, secret) {
		t.Fatalf("secret was not redacted: %q", got)
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatalf("ANSI escape sequence was not stripped: %q", got)
	}
	if len(got) > cfg.MaxLineWidth {
		t.Fatalf("output length = %d, want <= %d: %q", len(got), cfg.MaxLineWidth, got)
	}
}

func TestApplyStripsNestedANSIAndECMA48AndRedactsReassembledSecret(t *testing.T) {
	cfg := config.DefaultProfile()
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}

	nestedColor := "\x1b[\x1b[0m31mred\x1b[0m"
	if got := instance.Apply(nestedColor); got != "red" {
		t.Fatalf("nested ANSI = %q, want %q", got, "red")
	}

	nestedSecret := "sk-abcdefghij\x1b[\x1b[0m0mklmnopqrstuvwxyz"
	gotSecret := instance.Apply(nestedSecret)
	if gotSecret != "***" {
		t.Fatalf("nested ANSI secret = %q, want %q", gotSecret, "***")
	}

	ecma48 := "\x1b[?25l\x1b]0;window title\x07\x1b]8;;https://example.test\x1b\\link\x1b]8;;\x1b\\\x1bP1$r\x1b\\\x1b(B\x1b7ok\x1b8"
	if got := instance.Apply(ecma48); got != "linkok" {
		t.Fatalf("ECMA-48 strip = %q, want %q", got, "linkok")
	}

	// Unterminated lone ESC does not loop forever.
	if got := instance.Apply("keep\x1b"); got != "keep\x1b" {
		t.Fatalf("lone ESC = %q, want %q", got, "keep\x1b")
	}
}

func TestApplyReStripsANSIAndReMasksAfterSilenceRules(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.QuietRules = append(cfg.QuietRules, config.QuietRule{
		Name:        "inject-ansi-and-join",
		Pattern:     `\|SPLIT\|`,
		Replacement: "\x1b[31m",
	})
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}

	got := instance.Apply("sk-abcdefghij|SPLIT|klmnopqrstuvwxyz")
	if got != "***" {
		t.Fatalf("post-silence ANSI+secret = %q, want %q", got, "***")
	}
}

func TestApplyRedactsModernProviderTokens(t *testing.T) {
	instance, err := Compose(config.DefaultProfile())
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}
	tokens := []string{
		"AKIA0123456789ABCDEF",
		"ASIA0123456789ABCDEF",
		"sk-proj-abc123_def456_ghi7890",
		"sk-ant-api03-abcdefghijklmnopqrstuvwx",
		"ghp_" + strings.Repeat("a", 36),
		"github_pat_" + strings.Repeat("B", 22),
		"glpat-" + strings.Repeat("c", 20),
	}
	for _, tok := range tokens {
		got := instance.Apply("leak=" + tok + " end")
		if strings.Contains(got, tok) || got != "leak=*** end" {
			t.Fatalf("token %q was not redacted cleanly: got %q", tok, got)
		}
	}
}

func TestApplyTruncatesOnValidUTF8RuneBoundary(t *testing.T) {
	cfg := config.Config{StripANSI: false, MaxLineWidth: 2}
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}
	got := instance.Apply("aéb")
	if got != "a" || !utf8.ValidString(got) {
		t.Fatalf("mid-rune truncate = %q (valid=%v), want %q", got, utf8.ValidString(got), "a")
	}

	cfg.MaxLineWidth = 3
	instance, err = Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}
	if got := instance.Apply("aéb"); got != "aé" {
		t.Fatalf("exact boundary truncate = %q, want %q", got, "aé")
	}

	cfg.MaxLineWidth = 1
	instance, err = Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}
	if got := instance.Apply("é"); got != "" || !utf8.ValidString(got) {
		t.Fatalf("single-byte truncate of 2-byte rune = %q, want empty", got)
	}
}

func TestApplyNilMuterReturnsInput(t *testing.T) {
	var instance *Muter

	if got := instance.Apply("unchanged"); got != "unchanged" {
		t.Fatalf("nil muter Apply = %q, want unchanged", got)
	}
}

func TestApplyLeavesShortInputUntruncated(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.MaxLineWidth = 100
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}

	if got := instance.Apply("short"); got != "short" {
		t.Fatalf("Apply short input = %q, want short", got)
	}
}

func TestTruncateReturnsInputForDisabledOrEqualWidth(t *testing.T) {
	if got := truncate("abc", 0); got != "abc" {
		t.Fatalf("truncate disabled = %q, want abc", got)
	}
	if got := truncate("abc", -1); got != "abc" {
		t.Fatalf("truncate negative width = %q, want abc", got)
	}
	if got := truncate("abc", 3); got != "abc" {
		t.Fatalf("truncate equal width = %q, want abc", got)
	}
}

func TestComposeHonoursDisabledANSIStripping(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.StripANSI = false
	instance, err := Compose(cfg)
	if err != nil {
		t.Fatalf("Compose returned error: %v", err)
	}

	got := instance.Apply("\x1b[31mvisible\x1b[0m")

	if !strings.Contains(got, "\x1b[31m") {
		t.Fatalf("ANSI was stripped despite disabled setting: %q", got)
	}
}

func TestComposeRejectsInvalidRedactionPattern(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.MaskPatterns = append(cfg.MaskPatterns, "[")

	if _, err := Compose(cfg); err == nil {
		t.Fatalf("Compose returned nil error for invalid redaction pattern")
	}
}

func TestComposeRejectsInvalidSilenceRulePattern(t *testing.T) {
	cfg := config.DefaultProfile()
	cfg.QuietRules = append(cfg.QuietRules, config.QuietRule{
		Name:        "broken",
		Pattern:     "[",
		Replacement: "",
	})

	if _, err := Compose(cfg); err == nil {
		t.Fatalf("Compose returned nil error for invalid silence rule pattern")
	}
}
