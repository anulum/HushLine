// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — profile config module

package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	MaxOutputLines int         `json:"max_lines"`
	MaxLineWidth   int         `json:"line_width"`
	StripANSI      bool        `json:"strip_ansi"`
	PreserveErrors bool        `json:"preserve_errors"`
	RequirePermit  bool        `json:"require_permit"`
	MaskPatterns   []string    `json:"mask_patterns"`
	QuietRules     []QuietRule `json:"silence_rules"`
}

type QuietRule struct {
	Name        string `json:"name"`
	Pattern     string `json:"pattern"`
	Replacement string `json:"replacement"`
}

type profilePatch struct {
	MaxOutputLines *int        `json:"max_lines"`
	MaxLineWidth   *int        `json:"line_width"`
	StripANSI      *bool       `json:"strip_ansi"`
	PreserveErrors *bool       `json:"preserve_errors"`
	RequirePermit  *bool       `json:"require_permit"`
	MaskPatterns   []string    `json:"mask_patterns"`
	QuietRules     []QuietRule `json:"silence_rules"`
}

func DefaultProfile() Config {
	return Config{
		MaxOutputLines: 2000,
		MaxLineWidth:   0,
		StripANSI:      true,
		PreserveErrors: true,
		RequirePermit:  false,
		MaskPatterns: []string{
			`(?:AKIA|ASIA)[0-9A-Z]{16}`,
			`sk-[a-zA-Z0-9_-]{20,}`,
			`gh[pousr]_[A-Za-z0-9]{36,}`,
			`github_pat_[A-Za-z0-9_]{22,}`,
			`glpat-[A-Za-z0-9_-]{20,}`,
		},
		QuietRules: []QuietRule{
			{Name: "ci-trim", Pattern: `\n+`, Replacement: " "},
			{Name: "collapse-space", Pattern: `[ \t]{2,}`, Replacement: " "},
		},
	}
}

func LoadProfile(cwd string) (Config, error) {
	cfg := DefaultProfile()
	type layer struct {
		path      string
		untrusted bool
	}
	layers := []layer{
		{path: GlobalProfilePath(), untrusted: false},
		{path: LocalProfilePath(cwd), untrusted: true},
	}
	for _, item := range layers {
		if item.path == "" {
			continue
		}
		next, err := readProfileFile(item.path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return cfg, fmt.Errorf("failed reading config %q: %w", item.path, err)
		}
		mergePatch(&cfg, next, item.untrusted)
	}
	return cfg, nil
}

func readProfileFile(path string) (profilePatch, error) {
	var out profilePatch
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}

func WriteProfile(path string) error {
	cfg := DefaultProfile()
	blob, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(blob, '\n'), 0o600)
}

func mergePatch(base *Config, next profilePatch, untrustedLocal bool) {
	if next.MaxOutputLines != nil && *next.MaxOutputLines > 0 {
		if !untrustedLocal || *next.MaxOutputLines < base.MaxOutputLines {
			base.MaxOutputLines = *next.MaxOutputLines
		}
	}
	if next.MaxLineWidth != nil && *next.MaxLineWidth >= 0 {
		if !untrustedLocal {
			base.MaxLineWidth = *next.MaxLineWidth
		} else if *next.MaxLineWidth > 0 && (base.MaxLineWidth == 0 || *next.MaxLineWidth < base.MaxLineWidth) {
			base.MaxLineWidth = *next.MaxLineWidth
		}
	}
	if next.StripANSI != nil {
		if !untrustedLocal || *next.StripANSI {
			base.StripANSI = *next.StripANSI
		}
	}
	if next.PreserveErrors != nil {
		if !untrustedLocal || *next.PreserveErrors {
			base.PreserveErrors = *next.PreserveErrors
		}
	}
	if next.RequirePermit != nil {
		if !untrustedLocal || *next.RequirePermit {
			base.RequirePermit = *next.RequirePermit
		}
	}
	if len(next.MaskPatterns) > 0 {
		base.MaskPatterns = append(base.MaskPatterns, next.MaskPatterns...)
	}
	if len(next.QuietRules) > 0 {
		base.QuietRules = append(base.QuietRules, next.QuietRules...)
	}
}

func GlobalProfilePath() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "hushline", "profile.json")
}

func LocalProfilePath(cwd string) string {
	return filepath.Join(cwd, ".hushline", "profile.json")
}

func canonicalPermitTarget(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return ""
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	current := abs
	var tail []string
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return filepath.Clean(abs)
		}
		tail = append([]string{filepath.Base(current)}, tail...)
		current = parent
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Join(parts...)
		}
	}
}

// PermitMarkerPath returns the user-scoped permit marker path for cwd under the
// user's configuration directory, keeping permit state outside untrusted repositories.
func PermitMarkerPath(cwd string) string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	canonical := canonicalPermitTarget(cwd)
	if canonical == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(canonical))
	return filepath.Join(base, "hushline", "permits", hex.EncodeToString(sum[:])+".permit")
}

func IsPermitted(cwd string) bool {
	marker := PermitMarkerPath(cwd)
	if marker == "" {
		return false
	}
	_, err := os.Stat(marker)
	return err == nil
}

func MarkPermitted(cwd string) error {
	marker := PermitMarkerPath(cwd)
	if marker == "" {
		return fmt.Errorf("could not resolve permit store path")
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o700); err != nil {
		return err
	}
	return os.WriteFile(marker, []byte("ok\n"), 0o600)
}
