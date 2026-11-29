package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParse_ValidConfig(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de", "en"]
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Startseite"
        description: "Beschreibung"
      en:
        slug: "home"
        title: "Home"
        description: "Description"
`
	cfg, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Site.Name != "TestSite" {
		t.Errorf("expected site name 'TestSite', got %q", cfg.Site.Name)
	}
	if cfg.Site.BaseURL != "https://example.com" {
		t.Errorf("expected baseURL 'https://example.com', got %q", cfg.Site.BaseURL)
	}
	if cfg.I18n.DefaultLanguage != "de" {
		t.Errorf("expected default language 'de', got %q", cfg.I18n.DefaultLanguage)
	}
	if len(cfg.Pages) != 1 {
		t.Errorf("expected 1 page, got %d", len(cfg.Pages))
	}
}

func TestParse_AppliesDefaults(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
      en:
        slug: "home"
        title: "Home"
        description: "Desc"
`
	cfg, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.Port != "8080" {
		t.Errorf("expected default port '8080', got %q", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 15*time.Second {
		t.Errorf("expected default read timeout 15s, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.I18n.DefaultLanguage != "de" {
		t.Errorf("expected default language 'de', got %q", cfg.I18n.DefaultLanguage)
	}
	if cfg.Contact.MaxLinks != 2 {
		t.Errorf("expected default max links 2, got %d", cfg.Contact.MaxLinks)
	}
	if cfg.Mail.Port != 587 {
		t.Errorf("expected default mail port 587, got %d", cfg.Mail.Port)
	}
}

func TestParse_MissingSiteName(t *testing.T) {
	yaml := `
site:
  baseURL: "https://example.com"
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
      en:
        slug: "home"
        title: "Home"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for missing site name")
	}
}

func TestParse_MissingBaseURL(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
      en:
        slug: "home"
        title: "Home"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for missing baseURL")
	}
}

func TestParse_NoPages(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
pages: []
`
	// Pages can now be empty — they are loaded separately via content.Load()
	cfg, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Pages) != 0 {
		t.Errorf("expected 0 pages, got %d", len(cfg.Pages))
	}
}

func TestParse_MissingI18nForLanguage(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de", "en"]
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for missing i18n config")
	}
}

func TestParse_DuplicateSlugs(t *testing.T) {
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de", "en"]
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
      en:
        slug: "home"
        title: "Home"
        description: "Desc"
  - id: "other"
    template: "default"
    i18n:
      de:
        slug: "start"
        title: "Other"
        description: "Desc"
      en:
        slug: "other"
        title: "Other"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for duplicate slugs")
	}
}

func TestParse_EmptySlug(t *testing.T) {
	// Empty slug is allowed for id: "home" — activates single-page mode.
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de", "en"]
pages:
  - id: "home"
    template: "single"
    i18n:
      de:
        slug: ""
        title: "Start"
        description: "Desc"
      en:
        slug: ""
        title: "Home"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("expected no error for home page with empty slug (single-page mode), got: %v", err)
	}
}

func TestParse_EmptySlugNonHome(t *testing.T) {
	// Empty slug for a non-home page is still an error.
	yaml := `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de"]
pages:
  - id: "home"
    template: "single"
    i18n:
      de:
        slug: ""
        title: "Start"
        description: "Desc"
  - id: "about"
    i18n:
      de:
        slug: ""
        title: "About"
        description: "Desc"
`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for non-home page with empty slug")
	}
}

func TestParse_InvalidYAML(t *testing.T) {
	yaml := `{{{invalid yaml`
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/file.yaml", "")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

// minimalPagesYAML returns the minimum valid pages YAML for split-config tests.
func minimalPagesYAML() string {
	return `
site:
  name: "TestSite"
  baseURL: "https://example.com"
i18n:
  defaultLanguage: "de"
  languages: ["de"]
contentDir: "content"
`
}

// minimalConfigYAML returns a minimal operational config YAML.
func minimalConfigYAML() string {
	return `
mail:
  host: "localhost"
  port: 1025
`
}

// writeFile is a test helper that writes content to a file, creating parent dirs.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestLoad_StaticDir_AutoDetect(t *testing.T) {
	// When server.staticDir is NOT set but a static/ directory exists next to
	// pages.yaml, Load() should auto-detect and set StaticDir to its absolute path.
	dir := t.TempDir()

	configPath := filepath.Join(dir, "config", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")
	staticDir := filepath.Join(dir, "site", "static")

	writeFile(t, configPath, minimalConfigYAML())
	writeFile(t, pagesPath, minimalPagesYAML())
	os.MkdirAll(staticDir, 0o755)
	writeFile(t, filepath.Join(staticDir, "css", "style.css"), "body{}")

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.StaticDir != staticDir {
		t.Errorf("expected StaticDir %q (auto-detected), got %q", staticDir, cfg.Server.StaticDir)
	}
}

func TestLoad_StaticDir_AutoDetect_NoStaticDir(t *testing.T) {
	// When server.staticDir is NOT set and no static/ directory exists,
	// StaticDir should remain empty (no panic, no error).
	dir := t.TempDir()

	configPath := filepath.Join(dir, "config", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")

	writeFile(t, configPath, minimalConfigYAML())
	writeFile(t, pagesPath, minimalPagesYAML())
	// No static/ directory created.

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.StaticDir != "" {
		t.Errorf("expected empty StaticDir when no static/ directory exists, got %q", cfg.Server.StaticDir)
	}
}

func TestLoad_StaticDir_RelativePath(t *testing.T) {
	// A relative staticDir is resolved relative to the pages.yaml directory.
	dir := t.TempDir()

	configPath := filepath.Join(dir, "config", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")
	staticDir := filepath.Join(dir, "site", "assets")

	configYAML := minimalConfigYAML() + "\nserver:\n  staticDir: \"assets\"\n"
	writeFile(t, configPath, configYAML)
	writeFile(t, pagesPath, minimalPagesYAML())
	os.MkdirAll(staticDir, 0o755)

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := staticDir
	if cfg.Server.StaticDir != want {
		t.Errorf("expected StaticDir %q, got %q", want, cfg.Server.StaticDir)
	}
}

func TestLoad_StaticDir_AbsolutePath(t *testing.T) {
	// An absolute staticDir must not be joined again with pagesDir.
	// Previously filepath.Join(pagesDir, "/abs/path") produced /pagesDir/abs/path.
	dir := t.TempDir()

	configPath := filepath.Join(dir, "config", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")
	staticDir := filepath.Join(dir, "elsewhere", "static")

	configYAML := minimalConfigYAML() + "\nserver:\n  staticDir: \"" + staticDir + "\"\n"
	writeFile(t, configPath, configYAML)
	writeFile(t, pagesPath, minimalPagesYAML())
	os.MkdirAll(staticDir, 0o755)

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.StaticDir != staticDir {
		t.Errorf("absolute staticDir should be used as-is: want %q, got %q", staticDir, cfg.Server.StaticDir)
	}
}

func TestLoad_StaticDir_AutoDetect_SkippedWhenExplicitlySet(t *testing.T) {
	// When server.staticDir is explicitly set, auto-detection must not override it,
	// even if a static/ directory also exists next to pages.yaml.
	dir := t.TempDir()

	configPath := filepath.Join(dir, "config", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")
	staticDir := filepath.Join(dir, "site", "custom-static")
	autoDetectDir := filepath.Join(dir, "site", "static")

	configYAML := minimalConfigYAML() + "\nserver:\n  staticDir: \"custom-static\"\n"
	writeFile(t, configPath, configYAML)
	writeFile(t, pagesPath, minimalPagesYAML())
	os.MkdirAll(staticDir, 0o755)
	os.MkdirAll(autoDetectDir, 0o755) // should not be picked up

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.StaticDir != staticDir {
		t.Errorf("explicit staticDir should win over auto-detect: want %q, got %q", staticDir, cfg.Server.StaticDir)
	}
}

func TestLoad_RedirectsFromPagesFile(t *testing.T) {
	// Redirects are site structure — they live in pages.yaml and must survive
	// the split-config merge untouched (normalisation happens later, in the
	// redirects package, once the slug set is known).
	dir := t.TempDir()
	configPath := filepath.Join(dir, "deploy", "config.yaml")
	pagesPath := filepath.Join(dir, "site", "pages.yaml")
	writeFile(t, configPath, minimalConfigYAML())
	writeFile(t, pagesPath, minimalPagesYAML()+`
redirects:
  - from: "/souveraenitaet"
    to: "/plattform"
  - from: "/zielgruppen"
    to: "/leistungen#zielgruppen"
    status: 302
`)

	cfg, err := Load(configPath, pagesPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(cfg.Redirects) != 2 {
		t.Fatalf("got %d redirects, want 2", len(cfg.Redirects))
	}
	if cfg.Redirects[0].From != "/souveraenitaet" || cfg.Redirects[0].To != "/plattform" || cfg.Redirects[0].Status != 0 {
		t.Errorf("redirects[0] = %+v, want from=/souveraenitaet to=/plattform status=0 (default applied later)", cfg.Redirects[0])
	}
	if cfg.Redirects[1].Status != 302 {
		t.Errorf("redirects[1].Status = %d, want 302", cfg.Redirects[1].Status)
	}
}

const pathGateBase = `
site:
  name: "TestSite"
  baseURL: "https://example.com"
pages:
  - id: "home"
    template: "home"
    i18n:
      de:
        slug: "start"
        title: "Start"
        description: "Desc"
`

func TestParse_PathGate(t *testing.T) {
	cfg, err := Parse([]byte(pathGateBase + `
pathGate:
  enabled: true
  pathPrefix: "/members"
  contentDir: "members"
  cookieSecret: "0123456789abcdef0123456789abcdef"
  codes:
    - code: "cedar-frost-9"
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PathGate.PathPrefix != "/members" {
		t.Errorf("pathPrefix = %q, want /members", cfg.PathGate.PathPrefix)
	}
	if cfg.PathGate.CookieName != "path_gate_session" {
		t.Errorf("cookieName default = %q, want path_gate_session", cfg.PathGate.CookieName)
	}
	if cfg.PathGate.CookieMaxAge != 8*time.Hour {
		t.Errorf("cookieMaxAge default = %v, want 8h", cfg.PathGate.CookieMaxAge)
	}
}

func TestParse_PathGateInvalidPrefix(t *testing.T) {
	cases := map[string]string{
		"missing":            "",
		"root":               "/",
		"no leading slash":   "members",
		"trailing slash":     "/members/",
		"wildcard":           "/mem*bers",
		"parent segment":     "/a/../b",
		"built-in":           "/static",
		"beneath built-in":   "/api/v1",
		"gate route":         "/gate",
		"parent of built-in": "/js",
	}
	for name, prefix := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(pathGateBase + `
pathGate:
  enabled: true
  pathPrefix: "` + prefix + `"
  contentDir: "members"
  cookieSecret: "0123456789abcdef0123456789abcdef"
  codes:
    - code: "cedar-frost-9"
`))
			if err == nil {
				t.Fatalf("pathPrefix %q: expected a validation error, got nil", prefix)
			}
			if !strings.Contains(err.Error(), "pathGate.pathPrefix") {
				t.Errorf("error = %q, want it to name pathGate.pathPrefix", err.Error())
			}
		})
	}
}

func TestParse_LegacyArconGateKeyIsRejected(t *testing.T) {
	_, err := Parse([]byte(pathGateBase + `
arconGate:
  enabled: true
  contentDir: "arcon"
`))
	if err == nil {
		t.Fatal("expected an error for the removed arconGate key, got nil")
	}
	if !strings.Contains(err.Error(), "pathGate") {
		t.Errorf("error = %q, want a hint to rename the key to pathGate", err.Error())
	}
}

func TestParse_PathGateCookieNameMustDifferFromGate(t *testing.T) {
	_, err := Parse([]byte(pathGateBase + `
gate:
  enabled: true
  cookieName: "same"
  cookieSecret: "0123456789abcdef0123456789abcdef"
  codes:
    - code: "a-b-1"
pathGate:
  enabled: true
  pathPrefix: "/members"
  contentDir: "members"
  cookieName: "same"
  cookieSecret: "0123456789abcdef0123456789abcdef"
  codes:
    - code: "c-d-2"
`))
	if err == nil || !strings.Contains(err.Error(), "cookieName") {
		t.Fatalf("err = %v, want a cookie name collision error", err)
	}
}
