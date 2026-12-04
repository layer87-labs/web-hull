package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every shipped connector must load as a valid manifest and parse its
// template; required variables are set to a neutral example value.
func TestConnectors_LoadAndParse(t *testing.T) {
	t.Setenv("RNT_STATION_ID", "12345")
	t.Setenv("HOURS_URL", "https://hours.example.com/hours")
	paths, err := discover(filepath.Join("..", "..", "..", "connectors"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no connectors found")
	}
	for _, p := range paths {
		m, err := loadManifest(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if _, err := loadTemplate(m); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestConnectors_SyscaraRendersSyntheticListing(t *testing.T) {
	m, err := loadManifest(filepath.Join("..", "..", "..", "connectors", "syscara", "plugin.yaml"))
	if err != nil {
		t.Fatalf("loadManifest: %v", err)
	}
	tmpl, err := loadTemplate(m)
	if err != nil {
		t.Fatalf("loadTemplate: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join("testdata", "syscara-ads.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	items, err := selectItems(raw, m.Select)
	if err != nil {
		t.Fatalf("selectItems: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	for _, it := range items {
		for _, secret := range []string{"prices.purchase", "prices.b2b", "accounting", "user.seller", "store"} {
			if _, leaked := it[secret]; leaked {
				t.Errorf("%s leaked into item", secret)
			}
		}
	}
	items[0]["images"] = []Item{{"id": float64(11), "file": "https://cdn.example.com/aa/1500.jpg"}}

	html, err := renderHTML(tmpl, items)
	if err != nil {
		t.Fatalf("renderHTML: %v", err)
	}
	for _, want := range []string{
		"Example Maker Series 600",           // title
		"45.990 €",                           // formatNumber on prices.offer
		"EZ 03/2022",                         // date.registration
		"32.500 km",                          // mileage
		"https://cdn.example.com/aa/500.jpg", // card image resized
		"Neufahrzeug",                        // second listing is NEW
		"Preis auf Anfrage",                  // second listing has no price
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered fragment missing %q", want)
		}
	}
	if strings.Contains(html, "31000") || strings.Contains(html, "31.000") {
		t.Error("purchase price reached the rendered fragment")
	}
}

func TestConnectors_OpeningHoursRenderWeeklyAndClosings(t *testing.T) {
	t.Setenv("HOURS_URL", "https://hours.example.com/api/public/v1/handle/hours")
	raw, err := os.ReadFile(filepath.Join("testdata", "opening-hours.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	render := func(dir string) string {
		m, err := loadManifest(filepath.Join("..", "..", "..", "connectors", dir, "plugin.yaml"))
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		tmpl, err := loadTemplate(m)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		items, err := selectItems(raw, m.Select)
		if err != nil {
			t.Fatalf("%s: selectItems: %v", dir, err)
		}
		out, err := renderHTML(tmpl, items)
		if err != nil {
			t.Fatalf("%s: renderHTML: %v", dir, err)
		}
		return out
	}

	weekly := render("opening-hours")
	for _, want := range []string{
		`data-day="mon"`, `Monday`, `<span class="opening-hours-range">08:00&ndash;12:00</span>, <span class="opening-hours-range">13:00&ndash;17:00</span>`,
		`<span class="opening-hours-range">09:00&ndash;18:00</span>`, `<span class="opening-hours-closed">Closed</span>`, `Sunday`,
	} {
		if !strings.Contains(weekly, want) {
			t.Errorf("weekly table lacks %q:\n%s", want, weekly)
		}
	}
	if n := strings.Count(weekly, `class="opening-hours-day"`); n != 7 {
		t.Errorf("weekly table has %d day rows, want 7", n)
	}

	for _, want := range []string{`data-opening-hours-note hidden`, `data-text-closed-holiday="Closed today &ndash; public holiday ({name})"`, `<div class="opening-hours-block" data-opening-hours>`} {
		if !strings.Contains(weekly, want) {
			t.Errorf("weekly block lacks %q:\n%s", want, weekly)
		}
	}

	holidays := render("opening-hours-holidays")
	for _, want := range []string{
		`data-date="2026-12-25" data-open="false"`, `<time datetime="2026-12-25">25.12.2026</time>: <span class="opening-hours-holiday-name">1. Weihnachtstag</span> &ndash; <span class="opening-hours-closed">Closed</span>`,
		`data-date="2026-12-26" data-open="true"`, `<span class="opening-hours-range">10:00&ndash;14:00</span>`,
		`>Heilige &lt;Drei&gt; Könige<`,
	} {
		if !strings.Contains(holidays, want) {
			t.Errorf("holidays lack %q:\n%s", want, holidays)
		}
	}
	if n := strings.Count(holidays, `class="opening-hours-holiday"`); n != 3 {
		t.Errorf("%d holiday rows, want 3", n)
	}

	closings := render("opening-hours-closings")
	if !strings.Contains(closings, `data-from="2026-12-24" data-to="2027-01-02" data-reason="Company &lt;vacation&gt;"`) {
		t.Errorf("closings lack the data attributes:\n%s", closings)
	}
	for _, want := range []string{
		`24.12.2026</time> &ndash; <time datetime="2027-01-02">02.01.2027</time>: Company &lt;vacation&gt;`,
		`<time datetime="2027-03-05">05.03.2027</time>`,
	} {
		if !strings.Contains(closings, want) {
			t.Errorf("closings lack %q:\n%s", want, closings)
		}
	}
	if strings.Contains(closings, `&ndash; <time datetime="2027-03-05"`) {
		t.Errorf("a one-day closing must show a single date:\n%s", closings)
	}
}

// The script that marks today runs in the visitor's browser; its decisions are tested with node when it is installed.
func TestConnectors_OpeningHoursScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "--test", filepath.Join("..", "..", "..", "connectors", "opening-hours", "opening-hours.test.mjs")).CombinedOutput()
	if err != nil {
		t.Fatalf("node test failed: %v\n%s", err, out)
	}
}
