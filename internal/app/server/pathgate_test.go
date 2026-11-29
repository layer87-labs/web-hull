package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/layer87-labs/webhull/internal/pkg/config"
)

func pathGateServer(t *testing.T, prefix string) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>secret page</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := testSiteConfig(t, nil)
	cfg.PathGate = config.PathGateConfig{
		Enabled:      true,
		PathPrefix:   prefix,
		ContentDir:   dir,
		Title:        "Members",
		CookieName:   "path_gate_session",
		CookieMaxAge: 3600e9,
		CookieSecret: "0123456789abcdef0123456789abcdef",
		Codes:        []config.GateCode{{Code: "cedar-frost-9", Label: "demo"}},
	}
	srv, err := New(cfg, zap.NewNop())
	if err != nil {
		t.Fatalf("server.New failed: %v", err)
	}
	return srv
}

func postForm(srv *Server, path string, form url.Values) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	srv.Router().ServeHTTP(rec, req)
	return rec
}

func TestPathGate_ProtectsConfiguredPrefix(t *testing.T) {
	srv := pathGateServer(t, "/members")

	rec := do(srv, http.MethodGet, "/members/index.html")
	if rec.Code != http.StatusFound {
		t.Fatalf("anonymous request status = %d, want 302", rec.Code)
	}
	if got, want := rec.Header().Get("Location"), "/members/gate?redirect=%2Fmembers%2Findex.html"; got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}

	if rec := do(srv, http.MethodGet, "/members/gate"); rec.Code != http.StatusOK {
		t.Errorf("gate page status = %d, want 200", rec.Code)
	} else if !strings.Contains(rec.Body.String(), `action="/members/gate"`) {
		t.Error("gate form does not post to the configured prefix")
	}

	// The former fixed prefix is an ordinary, unknown path now.
	if rec := do(srv, http.MethodGet, "/arcon/index.html"); rec.Code != http.StatusNotFound {
		t.Errorf("/arcon status = %d, want 404", rec.Code)
	}
}

func TestPathGate_CorrectCodeGrantsAccess(t *testing.T) {
	srv := pathGateServer(t, "/members")

	rec := postForm(srv, "/members/gate", url.Values{"code": {"cedar-frost-9"}, "redirect": {"/members/index.html"}})
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/members/index.html" {
		t.Fatalf("login = %d %q, want 302 /members/index.html", rec.Code, rec.Header().Get("Location"))
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "path_gate_session" {
			session = c
		}
	}
	if session == nil {
		t.Fatalf("no path_gate_session cookie in %v", rec.Result().Cookies())
	}

	req := httptest.NewRequest(http.MethodGet, "/members/", nil)
	req.AddCookie(session)
	got := httptest.NewRecorder()
	srv.Router().ServeHTTP(got, req)
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), "secret page") {
		t.Errorf("authenticated request = %d %q, want 200 with the page", got.Code, got.Body.String())
	}
}

func TestPathGate_WrongCodeAndForeignRedirect(t *testing.T) {
	srv := pathGateServer(t, "/members")

	if rec := postForm(srv, "/members/gate", url.Values{"code": {"nope"}}); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong code status = %d, want 401", rec.Code)
	}

	rec := postForm(srv, "/members/gate", url.Values{"code": {"cedar-frost-9"}, "redirect": {"https://evil.example/x"}})
	if rec.Header().Get("Location") != "/members/" {
		t.Errorf("foreign redirect Location = %q, want /members/", rec.Header().Get("Location"))
	}
	rec = postForm(srv, "/members/gate", url.Values{"code": {"cedar-frost-9"}, "redirect": {"/elsewhere"}})
	if rec.Header().Get("Location") != "/members/" {
		t.Errorf("redirect outside the prefix Location = %q, want /members/", rec.Header().Get("Location"))
	}
}

func TestPathGate_RelaxedCSPOnlyBeneathPrefix(t *testing.T) {
	srv := pathGateServer(t, "/members")

	inside := do(srv, http.MethodGet, "/members/gate").Header().Get("Content-Security-Policy")
	if !strings.Contains(inside, "script-src 'self' 'unsafe-inline'") {
		t.Errorf("CSP beneath the prefix = %q, want the relaxed policy", inside)
	}
	outside := do(srv, http.MethodGet, "/produkte").Header().Get("Content-Security-Policy")
	if strings.Contains(outside, "'unsafe-inline'") && strings.Contains(outside, "script-src 'self' 'unsafe-inline'") {
		t.Errorf("CSP outside the prefix = %q, must stay strict", outside)
	}
}

func TestPathGate_PrefixCollidingWithPageSlugFailsStartup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := testSiteConfig(t, nil)
	cfg.PathGate = config.PathGateConfig{
		Enabled: true, PathPrefix: "/produkte", ContentDir: t.TempDir(),
		CookieName: "c", CookieSecret: "0123456789abcdef0123456789abcdef",
		Codes: []config.GateCode{{Code: "x"}},
	}
	_, err := New(cfg, zap.NewNop())
	if err == nil || !strings.Contains(err.Error(), "collides with the page slug") {
		t.Fatalf("err = %v, want a page slug collision", err)
	}
}

func TestPathGate_RedirectBeneathPrefixFailsStartup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := testSiteConfig(t, []config.RedirectConfig{{From: "/members/old", To: "/produkte"}})
	cfg.PathGate = config.PathGateConfig{PathPrefix: "/members", ContentDir: t.TempDir()}
	_, err := New(cfg, zap.NewNop())
	if err == nil || !strings.Contains(err.Error(), "built-in route") {
		t.Fatalf("err = %v, want a built-in route collision", err)
	}
}
