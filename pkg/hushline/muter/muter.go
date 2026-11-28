// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — muter support utilities

package muter

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/anulum/HushLine/pkg/hushline/config"
)

type QuietPattern struct {
	Name        string
	Pattern     *regexp.Regexp
	Replacement string
}

type Muter struct {
	stripANSI    bool
	maskRules    []QuietPattern
	quietRules   []QuietPattern
	maxLineWidth int
}

// ansiRe strips ECMA-48 escape sequences:
//   - CSI: ESC [ params intermediates final
//   - OSC: ESC ] payload (BEL | ST)
//   - DCS/SOS/PM/APC: ESC [PX^_] payload ST
//   - nF charset/designator sequences: ESC intermediates+ final
//   - 2-byte ESC sequences excluding multi-byte introducers (P, X, [, ], ^, _)
var ansiRe = regexp.MustCompile(
	"\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|[PX^_][^\x1b]*\x1b\\\\|[ -/]+[0-~]|[0-OQ-WY-Z\\\\\x60-~])",
)

func Compose(cfg config.Config) (*Muter, error) {
	r := Muter{
		stripANSI:    cfg.StripANSI,
		maxLineWidth: cfg.MaxLineWidth,
	}

	maskRules := make([]QuietPattern, 0, len(cfg.MaskPatterns))
	for _, pattern := range cfg.MaskPatterns {
		expr, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid redact pattern %q: %w", pattern, err)
		}
		maskRules = append(maskRules, QuietPattern{
			Name:        "redact",
			Pattern:     expr,
			Replacement: "***",
		})
	}

	quietRules := make([]QuietPattern, 0, len(cfg.QuietRules))
	for _, rr := range cfg.QuietRules {
		expr, err := regexp.Compile(rr.Pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid silence pattern %q: %w", rr.Pattern, err)
		}
		quietRules = append(quietRules, QuietPattern{
			Name:        rr.Name,
			Pattern:     expr,
			Replacement: rr.Replacement,
		})
	}
	r.maskRules = maskRules
	r.quietRules = quietRules
	return &r, nil
}

func stripANSIFixedPoint(input string) string {
	out := input
	for strings.IndexByte(out, '\x1b') >= 0 {
		next := ansiRe.ReplaceAllString(out, "")
		if next == out {
			break
		}
		out = next
	}
	return out
}

func applyRules(input string, rules []QuietPattern) string {
	out := input
	for _, r := range rules {
		out = r.Pattern.ReplaceAllString(out, r.Replacement)
	}
	return out
}

func (f *Muter) Apply(input string) string {
	if f == nil {
		return input
	}
	out := input
	if f.stripANSI {
		out = stripANSIFixedPoint(out)
	}
	out = applyRules(out, f.maskRules)
	out = applyRules(out, f.quietRules)
	if f.stripANSI && strings.IndexByte(out, '\x1b') >= 0 {
		cleaned := stripANSIFixedPoint(out)
		if cleaned != out {
			out = applyRules(cleaned, f.maskRules)
		}
	}
	if f.maxLineWidth > 0 {
		out = truncate(out, f.maxLineWidth)
	}
	return out
}

// truncate caps input to at most max UTF-8 bytes without splitting a multi-byte rune.
func truncate(input string, max int) string {
	if max <= 0 || len(input) <= max {
		return input
	}
	end := max
	for end > 0 && !utf8.RuneStart(input[end]) {
		end--
	}
	return input[:end]
}
