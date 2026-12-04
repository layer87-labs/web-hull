package plugin

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// renderData is passed to the render template.
type renderData struct {
	Items []Item
}

// funcMap provides small, generic helpers for render templates. Kept
// deliberately minimal — plugin templates are HTML authored by whoever
// wires up the plugin, not application code.
var funcMap = template.FuncMap{
	// formatDate LAYOUT V reformats an ISO date ("2026-12-24") with a Go time
	// layout ("02.01.2006"). A value that is not an ISO date is returned unchanged.
	"formatDate": func(layout string, v interface{}) interface{} {
		s, ok := v.(string)
		if !ok {
			return v
		}
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return v
		}
		return t.Format(layout)
	},
	"hasSuffix": strings.HasSuffix,
	"contains":  strings.Contains,
	"default": func(fallback, v interface{}) interface{} {
		if v == nil || v == "" {
			return fallback
		}
		return v
	},
	"index0": func(items []Item, i int) interface{} {
		if i < 0 || i >= len(items) {
			return nil
		}
		return items[i]
	},
	// replace swaps every occurrence of old in s — e.g. an image size in a
	// CDN URL. Argument order suits pipelines: {{.url | replace "1500" "sm"}}.
	"replace": func(old, replacement, s string) string {
		return strings.ReplaceAll(s, old, replacement)
	},
	"formatNumber": formatNumber,
	// toJSON serializes a value (typically an Item) to a JSON string, for
	// templates that need to hand an item's data to client-side JS — e.g. a
	// data-* attribute consumed by a gallery/detail widget. Returns a plain
	// string (not template.JS/template.HTMLAttr), so html/template still
	// HTML-escapes it correctly wherever it's interpolated — quotes and
	// markup inside upstream data can never break out of that context.
	"toJSON": func(v interface{}) (string, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(b), nil
	},
}

// loadTemplate parses the manifest's render template (relative to the
// plugin's own directory). html/template auto-escapes every interpolated
// value, so allowlisted-but-untrusted upstream data (item titles, labels,
// image URLs) can never break out of the surrounding markup.
func loadTemplate(m *Manifest) (*template.Template, error) {
	path := filepath.Join(m.dir, m.Render.Template)
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read render template %s: %w", path, err)
	}
	tmpl, err := template.New(m.Render.Template).Funcs(funcMap).Parse(string(body))
	if err != nil {
		return nil, fmt.Errorf("parse render template %s: %w", path, err)
	}
	return tmpl, nil
}

// renderHTML executes the template against the allowlisted items and
// returns the resulting HTML fragment.
func renderHTML(tmpl *template.Template, items []Item) (string, error) {
	var b strings.Builder
	if err := tmpl.Execute(&b, renderData{Items: items}); err != nil {
		return "", fmt.Errorf("execute render template: %w", err)
	}
	return b.String(), nil
}

// formatNumber renders a JSON number (or numeric string) with a fixed
// number of decimals and the given separators, e.g.
// {{formatNumber .price 0 "." ","}} turns 67270 into "67.270". A value
// that is not a number is returned unchanged, so a template never fails
// on an upstream field that is occasionally empty or textual.
func formatNumber(v interface{}, decimals int, thousandsSep, decimalSep string) string {
	var f float64
	switch t := v.(type) {
	case float64:
		f = t
	case int:
		f = float64(t)
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		if err != nil {
			return t
		}
		f = parsed
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}

	s := strconv.FormatFloat(f, 'f', decimals, 64)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac, _ := strings.Cut(s, ".")

	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteString(thousandsSep)
		}
		b.WriteRune(r)
	}
	if frac != "" {
		b.WriteString(decimalSep)
		b.WriteString(frac)
	}
	return sign + b.String()
}
