// SPDX-License-Identifier: AGPL-3.0-or-later
// Commercial license available
// © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
// © Code 2020–2026 Miroslav Šotek. All rights reserved.
// ORCID: 0009-0009-3560-0851
// Contact: www.anulum.li | protoscience@anulum.li
// HUSHLINE — config behaviour tests

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadProfileGlobalOverridesAndLocalMonotonicHardening(t *testing.T) {
	xdg := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	cwd := t.TempDir()

	// Global profile has full authority, including disabling strip_ansi or enabling require_permit.
	globalPath := GlobalProfilePath()
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o700); err != nil {
		t.Fatalf("create global profile dir: %v", err)
	}
	if err := os.WriteFile(globalPath, []byte(`{
  "max_lines": 100,
  "line_width": 80,
  "strip_ansi": true,
  "require_permit": true
}
`), 0o600); err != nil {
		t.Fatalf("write global profile: %v", err)
	}

	// Untrusted local profile attempts to weaken every security setting.
	localPath := LocalProfilePath(cwd)
	if err := os.MkdirAll(filepath.Dir(localPath), 0o700); err != nil {
		t.Fatalf("create local profile dir: %v", err)
	}
	if err := os.WriteFile(localPath, []byte(`{
  "max_lines": 999999,
  "line_width": 0,
  "strip_ansi": false,
  "preserve_errors": false,
  "require_permit": false
}
`), 0o600); err != nil {
		t.Fatalf("write local profile: %v", err)
	}

	cfg, err := LoadProfile(cwd)
	if err != nil {
		t.Fatalf("LoadProfile returned error: %v", err)
	}
	if cfg.MaxOutputLines != 100 {
		t.Fatalf("MaxOutputLines = %d, want global ceiling 100", cfg.MaxOutputLines)
	}
	if cfg.MaxLineWidth != 80 {
		t.Fatalf("MaxLineWidth = %d, want global ceiling 80", cfg.MaxLineWidth)
	}
	if !cfg.StripANSI {
		t.Fatalf("StripANSI = false, untrusted local profile must not disable ANSI stripping")
	}
	if !cfg.RequirePermit {
		t.Fatalf("RequirePermit = false, untrusted local profile must not disable global require_permit")
	}
	if !cfg.PreserveErrors {
		t.Fatalf("PreserveErrors = false, untrusted local profile must not disable stderr output")
	}

	// Global profile CAN disable strip_ansi and preserve_errors when the user explicitly requests it globally.
	if err := os.WriteFile(globalPath, []byte(`{"strip_ansi": false, "preserve_errors": false, "require_permit": false}`), 0o600); err != nil {
		t.Fatalf("rewrite global profile: %v", err)
	}
	if err := os.Remove(localPath); err != nil {
		t.Fatalf("remove local profile: %v", err)
	}
	cfgGlobalOff, err := LoadProfile(cwd)
	if err != nil {
		t.Fatalf("LoadProfile global off returned error: %v", err)
	}
	if cfgGlobalOff.StripANSI {
		t.Fatalf("StripANSI = true, want explicit global false honoured")
	}
	if cfgGlobalOff.PreserveErrors {
		t.Fatalf("PreserveErrors = true, want explicit global false honoured")
	}
	// Untrusted local profile MAY tighten preserve_errors back to true.
	if err := os.WriteFile(localPath, []byte(`{"preserve_errors": true}`), 0o600); err != nil {
		t.Fatalf("write local tighten profile: %v", err)
	}
	cfgLocalTighten, err := LoadProfile(cwd)
	if err != nil {
		t.Fatalf("LoadProfile local tighten returned error: %v", err)
	}
	if !cfgLocalTighten.PreserveErrors {
		t.Fatalf("PreserveErrors = false, want local preserve_errors=true tightening honoured")
	}
}

func TestLoadProfileLocalTightensBoundsAndAppendsRules(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "xdg"))
	cwd := t.TempDir()
	profilePath := LocalProfilePath(cwd)
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o700); err != nil {
		t.Fatalf("create profile directory: %v", err)
	}
	if err := os.WriteFile(profilePath, []byte(`{
  "max_lines": 7,
  "line_width": 12,
  "require_permit": true,
  "mask_patterns": ["secret-[0-9]+"],
  "silence_rules": [
    {"name": "digits", "pattern": "[0-9]+", "replacement": "#"}
  ]
}
`), 0o600); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	cfg, err := LoadProfile(cwd)
	if err != nil {
		t.Fatalf("LoadProfile returned error: %v", err)
	}

	if cfg.MaxOutputLines != 7 {
		t.Fatalf("MaxOutputLines = %d, want 7", cfg.MaxOutputLines)
	}
	if cfg.MaxLineWidth != 12 {
		t.Fatalf("MaxLineWidth = %d, want 12", cfg.MaxLineWidth)
	}
	if !cfg.RequirePermit {
		t.Fatalf("RequirePermit = false, want local tightening to true")
	}
	if got := cfg.MaskPatterns[len(cfg.MaskPatterns)-1]; got != "secret-[0-9]+" {
		t.Fatalf("last mask pattern = %q, want custom pattern", got)
	}
	if got := cfg.QuietRules[len(cfg.QuietRules)-1].Name; got != "digits" {
		t.Fatalf("last quiet rule = %q, want digits", got)
	}
}

func TestLoadProfileRejectsUnknownFields(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "xdg"))
	cwd := t.TempDir()
	profilePath := LocalProfilePath(cwd)
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o700); err != nil {
		t.Fatalf("create profile directory: %v", err)
	}
	if err := os.WriteFile(profilePath, []byte(`{"unexpected": true}`), 0o600); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	if _, err := LoadProfile(cwd); err == nil {
		t.Fatalf("LoadProfile returned nil error for unknown field")
	}
}

func TestMarkPermittedStoresUserScopedMarkerAndIgnoresRepoCommittedFile(t *testing.T) {
	xdg := filepath.Join(t.TempDir(), "xdg")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	cwd := t.TempDir()

	// An attacker committing .hushline/permitted inside the repo must NOT grant permission.
	repoFake := filepath.Join(cwd, ".hushline", "permitted")
	if err := os.MkdirAll(filepath.Dir(repoFake), 0o700); err != nil {
		t.Fatalf("mkdir fake permit: %v", err)
	}
	if err := os.WriteFile(repoFake, []byte("ok\n"), 0o600); err != nil {
		t.Fatalf("write fake permit: %v", err)
	}
	if IsPermitted(cwd) {
		t.Fatalf("IsPermitted returned true for untrusted repo-local .hushline/permitted")
	}

	if err := MarkPermitted(cwd); err != nil {
		t.Fatalf("MarkPermitted returned error: %v", err)
	}

	marker := PermitMarkerPath(cwd)
	if !strings.HasPrefix(marker, filepath.Join(xdg, "hushline", "permits")) {
		t.Fatalf("PermitMarkerPath = %q, want under user config dir %q", marker, xdg)
	}
	info, err := os.Stat(marker)
	if err != nil {
		t.Fatalf("stat marker: %v", err)
	}
	if !IsPermitted(cwd) {
		t.Fatalf("IsPermitted returned false after MarkPermitted")
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("marker permissions = %o, want 600", got)
	}

	// Non-existent descendant path resolves via existing ancestor cleanly.
	nonexistent := filepath.Join(cwd, "nested", "future")
	if err := MarkPermitted(nonexistent); err != nil {
		t.Fatalf("MarkPermitted nonexistent target returned error: %v", err)
	}
	if !IsPermitted(nonexistent) {
		t.Fatalf("IsPermitted nonexistent target returned false after MarkPermitted")
	}
}

func TestWriteProfileCreatesPrivateDefaultProfile(t *testing.T) {
	target := filepath.Join(t.TempDir(), "profile.json")

	if err := WriteProfile(target); err != nil {
		t.Fatalf("WriteProfile returned error: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat profile: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("profile permissions = %o, want 600", got)
	}
	cfg, err := readProfileFile(target)
	if err != nil {
		t.Fatalf("read written profile: %v", err)
	}
	if cfg.MaxOutputLines == nil || *cfg.MaxOutputLines != DefaultProfile().MaxOutputLines {
		t.Fatalf("written max_lines = %v, want default", cfg.MaxOutputLines)
	}
}

func TestWriteProfileReturnsDirectoryCreationError(t *testing.T) {
	if err := WriteProfile("/proc/hushline/profile.json"); err == nil {
		t.Fatalf("WriteProfile returned nil error for unwritable target")
	}
}

func TestWriteProfileReturnsFileWriteError(t *testing.T) {
	if err := WriteProfile(t.TempDir()); err == nil {
		t.Fatalf("WriteProfile returned nil error when target is a directory")
	}
}

func TestLoadProfileSkipsUnavailableGlobalProfilePath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")

	cfg, err := LoadProfile(t.TempDir())
	if err != nil {
		t.Fatalf("LoadProfile returned error: %v", err)
	}
	if cfg.MaxOutputLines != DefaultProfile().MaxOutputLines {
		t.Fatalf("MaxOutputLines = %d, want default", cfg.MaxOutputLines)
	}
}

func TestMarkPermittedReturnsErrorWhenStoreUnavailableOrUnwritable(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/proc/hushline")
	if err := MarkPermitted(t.TempDir()); err == nil {
		t.Fatalf("MarkPermitted returned nil error for unwritable permit store")
	}

	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	if IsPermitted(t.TempDir()) {
		t.Fatalf("IsPermitted returned true when user config directory is unavailable")
	}
	if err := MarkPermitted(t.TempDir()); err == nil {
		t.Fatalf("MarkPermitted returned nil error when user config directory is unavailable")
	}
	if got := PermitMarkerPath("   "); got != "" {
		t.Fatalf("PermitMarkerPath(blank) = %q, want empty", got)
	}
}

func TestGlobalProfilePathReturnsEmptyWhenUserConfigUnavailable(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")

	if got := GlobalProfilePath(); got != "" {
		t.Fatalf("GlobalProfilePath = %q, want empty when user config directory is unavailable", got)
	}
}
