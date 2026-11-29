package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeManifest(t *testing.T, dir, name, yaml string) {
	t.Helper()
	pluginDir := filepath.Join(dir, name)
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "fragment.tmpl.html"), []byte("<div>{{len .Items}}</div>"), 0o644); err != nil {
		t.Fatalf("write template: %v", err)
	}
}

const validManifest = `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: testsource
source:
  url: https://api.example.com/v1/items
  query:
    locale: de-DE
  headers:
    Authorization: "${TEST_TOKEN}"
select:
  root: items
  fields:
    - id
    - name
render:
  template: fragment.tmpl.html
  into:
    page: vermietung
    contentKey: fleet
csp:
  imgSrc:
    - https://cdn.example.com
`

func TestLoadManifest_Valid(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "test", validManifest)

	t.Setenv("TEST_TOKEN", "secret-value")

	m, err := loadManifest(filepath.Join(dir, "test", "plugin.yaml"))
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	if m.Name != "testsource" {
		t.Errorf("Name = %q, want testsource", m.Name)
	}
	if m.Source.Headers["Authorization"] != "secret-value" {
		t.Errorf("header not expanded, got %q", m.Source.Headers["Authorization"])
	}
	if m.Source.Type != "http" {
		t.Errorf("Type default = %q, want http", m.Source.Type)
	}
	if m.Source.Timeout <= 0 {
		t.Error("Timeout default not applied")
	}
}

func TestLoadManifest_LiteralSecretRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: leaky
source:
  url: https://api.example.com/v1/items
  headers:
    Authorization: "Bearer sk-literal-secret-123"
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "leaky", bad)

	_, err := loadManifest(filepath.Join(dir, "leaky", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for literal secret in header, got nil")
	}
}

func TestLoadManifest_PartialEnvRefRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: leaky2
source:
  url: https://api.example.com/v1/items
  headers:
    Authorization: "Bearer ${TOKEN}"
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "leaky2", bad)

	_, err := loadManifest(filepath.Join(dir, "leaky2", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error: header value is not purely a ${VAR} reference")
	}
}

func TestLoadManifest_LiteralQuerySecretRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: querysecret
source:
  url: https://api.example.com/v1/items
  query:
    key: "AIzaSyRealLookingLiteralKey1234567890"
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "querysecret", bad)

	_, err := loadManifest(filepath.Join(dir, "querysecret", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for literal secret in query param named \"key\"")
	}
}

func TestLoadManifest_LiteralAppidQueryRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: appidsecret
source:
  url: https://api.openweathermap.org/data/2.5/weather
  query:
    appid: "literal-owm-key"
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "appidsecret", bad)

	_, err := loadManifest(filepath.Join(dir, "appidsecret", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for literal secret in query param named \"appid\"")
	}
}

func TestLoadManifest_QuerySecretRefAccepted(t *testing.T) {
	dir := t.TempDir()
	good := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: querysecretref
source:
  url: https://api.example.com/v1/items
  query:
    key: "${MAPS_API_KEY}"
    locale: de-DE
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "querysecretref", good)
	t.Setenv("MAPS_API_KEY", "resolved-at-runtime")

	m, err := loadManifest(filepath.Join(dir, "querysecretref", "plugin.yaml"))
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	if m.Source.Query["key"] != "resolved-at-runtime" {
		t.Errorf("query key not expanded, got %q", m.Source.Query["key"])
	}
	if m.Source.Query["locale"] != "de-DE" {
		t.Errorf("ordinary query param should pass through untouched, got %q", m.Source.Query["locale"])
	}
}

func TestLoadManifest_OrdinaryQueryParamsUnaffected(t *testing.T) {
	dir := t.TempDir()
	good := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: ordinaryquery
source:
  url: https://api.example.com/v1/items
  query:
    locale: de-DE
    page: "0"
    station: "12345"
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "ordinaryquery", good)

	if _, err := loadManifest(filepath.Join(dir, "ordinaryquery", "plugin.yaml")); err != nil {
		t.Fatalf("ordinary literal query params should not be flagged as secrets: %v", err)
	}
}

func TestLoadManifest_EnrichLiteralQuerySecretRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: enrichquerysecret
source: { url: https://api.example.com/v1/items }
select: { fields: [id] }
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
enrich:
  source:
    url: https://api.example.com/v1/items/{id}/details
    query:
      access_token: "literal-token-value"
  select:
    fields: [minDate]
`
	writeManifest(t, dir, "enrichquerysecret", bad)

	_, err := loadManifest(filepath.Join(dir, "enrichquerysecret", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for literal secret in enrich.source.query param named \"access_token\"")
	}
}

func TestLoadManifest_EmptyFieldsRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: nofields
source:
  url: https://api.example.com/v1/items
select: {}
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "nofields", bad)

	_, err := loadManifest(filepath.Join(dir, "nofields", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for empty select.fields (deny by default)")
	}
}

func TestLoadManifest_WrongAPIVersionRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: v2
kind: HTTPDataSource
name: wrongver
source: { url: https://api.example.com/v1/items }
select: { fields: [id] }
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "wrongver", bad)

	_, err := loadManifest(filepath.Join(dir, "wrongver", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for unsupported apiVersion")
	}
}

func TestLoadManifest_WildcardCSPRejected(t *testing.T) {
	dir := t.TempDir()
	bad := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: wildcsp
source: { url: https://api.example.com/v1/items }
select: { fields: [id] }
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
csp:
  imgSrc: ["https://*.example.com"]
`
	writeManifest(t, dir, "wildcsp", bad)

	_, err := loadManifest(filepath.Join(dir, "wildcsp", "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for wildcard csp.imgSrc")
	}
}

func TestLoadManifest_MissingTemplateRejected(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "notmpl")
	os.MkdirAll(pluginDir, 0o755)
	os.WriteFile(filepath.Join(pluginDir, "plugin.yaml"), []byte(`
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: notmpl
source: { url: https://api.example.com/v1/items }
select: { fields: [id] }
render:
  template: does-not-exist.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`), 0o644)

	_, err := loadManifest(filepath.Join(pluginDir, "plugin.yaml"))
	if err == nil {
		t.Fatal("expected error for missing render.template file")
	}
}

func TestDiscover_MissingDirIsNotError(t *testing.T) {
	paths, err := discover(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("discover on missing dir: %v", err)
	}
	if len(paths) != 0 {
		t.Errorf("expected no plugins, got %v", paths)
	}
}

func TestDiscover_FindsManifests(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "a", validManifest)
	writeManifest(t, dir, "b", validManifest)
	os.MkdirAll(filepath.Join(dir, "not-a-plugin"), 0o755) // dir without plugin.yaml

	paths, err := discover(dir)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 manifests, got %d: %v", len(paths), paths)
	}
}

const basicAuthManifest = `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: basicauth
source:
  url: https://api.example.com/v1/items
  auth:
    basic:
      username: "${TEST_API_USER}"
      password: %s
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into:
    page: p
    contentKey: k
`

func TestLoadManifest_BasicAuthExpandedVerbatim(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "basicauth", fmt.Sprintf(basicAuthManifest, `"${TEST_API_PASSWORD}"`))
	t.Setenv("TEST_API_USER", "user")
	// Characters that would break the YAML if the password were expanded
	// into the document before parsing.
	t.Setenv("TEST_API_PASSWORD", `pa"ss: #word`)

	m, err := loadManifest(filepath.Join(dir, "basicauth", "plugin.yaml"))
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	if m.Source.Auth.Basic.Username != "user" || m.Source.Auth.Basic.Password != `pa"ss: #word` {
		t.Errorf("auth = %+v, want user / pa\"ss: #word", m.Source.Auth.Basic)
	}
}

func TestLoadManifest_LiteralBasicAuthRejected(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "basicauth", fmt.Sprintf(basicAuthManifest, `"hunter2"`))
	if _, err := loadManifest(filepath.Join(dir, "basicauth", "plugin.yaml")); err == nil {
		t.Fatal("expected literal basic auth password to be rejected")
	}
}

func TestLoadManifest_EnrichRootWithoutAsRejected(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "enrichroot", `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: enrichroot
source:
  url: https://api.example.com/v1/items
select:
  fields: [id, media]
enrich:
  source:
    idField: "media[].id"
    url: https://api.example.com/v1/media
    query:
      ids: "[{media[].id}]"
  select:
    root: data
    fields: [url]
render:
  template: fragment.tmpl.html
  into:
    page: p
    contentKey: k
`)
	if _, err := loadManifest(filepath.Join(dir, "enrichroot", "plugin.yaml")); err == nil {
		t.Fatal("expected enrich.select.root without enrich.select.as to be rejected")
	}
}

func TestLoadManifest_UnsetPathVariableFailsClearly(t *testing.T) {
	dir := t.TempDir()
	m := `
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: unsetvar
source:
  url: https://api.example.com/int/${WEBHULL_TEST_UNSET_STATION}/v1/articles
select:
  fields: [id]
render:
  template: fragment.tmpl.html
  into: { page: vermietung, contentKey: fleet }
`
	writeManifest(t, dir, "unsetvar", m)

	_, err := loadManifest(filepath.Join(dir, "unsetvar", "plugin.yaml"))
	if err == nil || !strings.Contains(err.Error(), "empty path segment") {
		t.Fatalf("want empty path segment error, got %v", err)
	}
}
