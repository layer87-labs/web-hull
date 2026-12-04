---
sidebar_position: 7
title: Plugins
---

# Plugins

Declarative data-source plugins: fetch JSON from an external REST API on a background
schedule, allowlist which fields leave the backend, render an HTML fragment, and inject
it into a page's content — no code, no compilation, no container rebuild to swap the
data source. Not tied to any one API or vertical: a rental fleet, an inventory feed, a
social media API, or any other JSON endpoint can be wired up the same way.

## How it works

```
plugins/
  rentandtravel/
    plugin.yaml            ← manifest: source, field allowlist, render target
    fleet.tmpl.html         ← html/template fragment
```

At startup, webhull discovers every `plugin.yaml` under `pluginsDir`, validates it, does
one bounded initial fetch, and starts a background refresh loop. Requests never trigger a
fetch — `buildPageData()` only reads the last successfully rendered fragment from memory.
A page whose frontmatter references the plugin's `contentKey` renders through the
existing `Content()` / `HasContent()` methods, same as any other content section — **no
template changes are required** to consume a plugin.

```
background: fetch → allowlist fields → render html/template → cache
request:    Page.ID → cached HTML → Content(key) → @templ.Raw(...)
```

## Manifest

```yaml
apiVersion: webhull.layer87.de/v1
kind: HTTPDataSource
name: rentandtravel

source:
  url: https://api.example.com/v1/articles
  query:
    locale: de-DE
    station: "12345"
  headers:
    Authorization: "${RNT_TOKEN}"     # optional — must be exactly ${VAR} or ${VAR:default}
  auth:                                # optional — HTTP Basic, see "Authentication"
    basic:
      username: "${API_USER}"
      password: "${API_PASSWORD}"
  timeout: 8s                          # default 8s
  refreshInterval: 15m                 # default 15m, minimum 30s
  staleWhileError: 24h                 # default 24h

select:
  root: articles                       # dot path to the collection in the response; empty = the response itself
  fields:                              # allowlist — nothing else reaches the template
    - id
    - make
    - model
    - images.outside.medium

render:
  template: fleet.tmpl.html            # resolved relative to plugin.yaml
  into:
    page: vermietung                   # the page's stable id (frontmatter "id:"), not its slug
    contentKey: fleet                  # referenced via data.Content("fleet") in the page template

csp:
  imgSrc:
    - https://cdn.example.com          # exact origins only — extends img-src
```

### Collections: arrays and keyed objects

`select.root` resolves to the collection of items. Two shapes are accepted:

- an **array** of objects: `{"articles": [{...}, {...}]}`
- an **object whose values are all objects**, as returned by APIs that key records by
  id: `{"17": {...}, "42": {...}}`. Items keep the key order of the response.

An object that mixes records with scalars or arrays (`{"items": [...], "total": 3}`) is
a wrapper, not a collection; it's an error rather than an empty fragment, since it
almost always means `root` points one level too high.

### Authentication

Header-based tokens go in `source.headers`. For HTTP Basic, use `source.auth.basic`
instead of pre-encoding an `Authorization` header:

```yaml
source:
  url: https://api.example.com/v1/items
  auth:
    basic:
      username: "${API_USER}"
      password: "${API_PASSWORD}"
```

Supply the values as environment variables, in Kubernetes typically via `secretKeyRef`
from a Secret. `${VAR}` references are expanded inside each YAML value, after parsing, so
a password containing quotes, colons or `#` can't change how the manifest parses.
`enrich.source.auth` takes the same block; it isn't inherited from `source`.

### Security rules enforced at load time

- **`select.fields` cannot be empty.** Deny by default — a plugin with no allowlist has
  nothing to render, on purpose.
- **`source.headers` values must be exactly `${VAR}` or `${VAR:default}`.** A literal
  value (or a value with anything else mixed in) is a startup error — the manifest is the
  one place a secret could accidentally get committed, so partial matches are rejected,
  not just obvious ones. `enrich.source.headers` follows the same rule.
- **`source.auth.basic.username` and `.password` must be exactly `${VAR}` or
  `${VAR:default}`**, same as headers. `enrich.source.auth` follows the same rule.
- **`source.query` values under a credential-shaped key are held to the same rule.** Many
  mainstream APIs (Google, OpenWeatherMap, ...) pass their API key via the query string,
  not a header — `?key=...`, `?appid=...`, `?api_key=...`. Any query parameter whose name
  contains `key`, `token`, `secret`, `password`/`passwd`/`pwd`, `auth`, `credential`, or
  `appid` (case-insensitive, `_`/`-` ignored) must be `${VAR}`/`${VAR:default}` too.
  Ordinary parameters (`locale`, `page`, `station`, ...) are unaffected. A false positive
  on a parameter that genuinely isn't a credential is resolved by renaming it — there's no
  override.
- **`csp.imgSrc` entries must be exact origins, no wildcards.**
- **Two plugins cannot target the same `page`/`contentKey`**, and plugin `name`s must be
  unique — both are startup errors.
- **`render.template` must exist next to `plugin.yaml`** at load time.

### Field allowlisting

`select.fields` lists dot paths into each item's JSON object, e.g.
`images.outside.medium`. Only listed paths are extracted; everything else in the
upstream response — internal IDs, session tokens, unrelated metadata — never leaves the
allowlist step. A path that doesn't resolve for a given item is simply omitted, not an
error (upstream APIs don't always send every field for every item).

## Rendering

`render.template` is an [`html/template`](https://pkg.go.dev/html/template) file,
auto-escaping every interpolated value — allowlisted-but-untrusted upstream data (titles,
labels, image URLs) can never break out of the surrounding markup. It receives:

```go
type renderData struct {
    Items []Item // Item is map[string]interface{}, keyed by the exact dot path from select.fields
}
```

```html
{{range .Items}}
<article class="fleet-card">
  <img src="{{index . "images.outside.medium"}}" alt="{{index . "make"}} {{index . "model"}}">
  <h3>{{index . "make"}} {{index . "model"}}</h3>
</article>
{{end}}
```

Small helpers are available: `hasSuffix`, `contains`, `default`, `replace`,
`formatNumber`, `formatDate` and `toJSON`.

- `formatDate LAYOUT V` reformats an ISO date with a Go time layout:
  `{{index . "from" | formatDate "02.01.2006"}}` turns `2026-12-24` into `24.12.2026`.
  A value that is not an ISO date is returned unchanged.

- `replace OLD NEW S` swaps every occurrence, with the argument order that suits
  pipelines: `{{index . "image" | replace "large" "small"}}`.
- `formatNumber V DECIMALS THOUSANDS_SEP DECIMAL_SEP` formats a JSON number or numeric
  string: `{{formatNumber (index . "price") 0 "." ","}}` turns `67270` into `67.270`.
  A value that isn't a number is returned unchanged.
- `toJSON` — serializes
a value (typically the current item, `{{toJSON .}}`) to a JSON string, for templates that
hand item data to client-side JS (e.g. a `data-*` attribute a gallery/detail widget reads).
It returns a plain string, so `html/template`'s contextual auto-escaping still applies
wherever it's interpolated — safe to use inside an HTML attribute even when upstream data
contains quotes or markup.

## Configuration

```yaml
# pages.yaml — plugins are part of a site's content, like contentDir
pluginsDir: "plugins"
```

Resolves relative to the file that defines it, same rule as `contentDir`. A missing
`pluginsDir` (or the directory not existing) is not an error — plugins are opt-in.

## Consuming a plugin from a page

There are two ways to pull a plugin's rendered fragment into a page, depending on the
page's content format (see [Content Templates](../content/templates.md)):

**A page using typed or named sections** — call `data.Content("fleet")` /
`data.HasContent("fleet")` from the `.templ` template, exactly like any other named
content key. This is the only option available to a `.templ` file, since sections are
resolved before the template runs.

**A raw-body page** (a content file with no section markers — the whole file is one
custom HTML document, resolved via `Content("body")`) — write an inline marker at the
injection point:

```html
---
id: vermietung
template: single
slug: "vermietung"
title: "Vermietung"
---
<section>
  <h2>Fahrzeuge &amp; Konditionen</h2>
  <!-- plugin: fleet -->
</section>
```

`Content(key)` scans whatever string it returns — including the entire raw `"body"`
value — for `<!-- plugin: NAME -->` markers and replaces each with that plugin's
rendered fragment (empty string if the plugin has no data yet, e.g. before its first
fetch completes). This mirrors the existing `<!-- section: name -->` marker syntax and
needs no page-template changes: it works for any content key, on any template, including
fully custom pages that manage their own HTML structure end to end.

## Enrich: a follow-up request per item

Sometimes the list endpoint doesn't carry everything you need — e.g. a per-vehicle
availability calendar that lives at its own URL. `enrich` fetches one additional resource
per item, during the same background refresh cycle, and merges the selected fields into
that item before rendering. Still never touches the request path — N extra requests
happen once per refresh interval, not once per page view.

```yaml
enrich:
  source:
    idField: id                # base item field substituted into the placeholder below; default "id"
    url: https://api.example.com/v1/items/{id}/availability
    query:
      id: "{id}"                # placeholder also works inside query values
    timeout: 8s                 # default 8s
    maxConcurrency: 5           # default 5 — bounds concurrent per-item requests
  select:
    fields: [minDate, maxDate, availableDays]  # response is a single object, no "root"
```

The `{<idField>}` placeholder must appear in `source.url` or at least one `source.query`
value — a manifest where it's missing is rejected at load time (every item would
otherwise fetch the identical URL).

### Enrich from a list field into a collection

Some details can only be resolved in one batch request over ids that an item holds as a
list. A typical case is images the list endpoint only references by media id. Two
additions cover this:

- `idField: media[].id` joins the `id` of every element of the item's `media` list with
  commas; `idField: tags[]` joins the elements themselves. An item whose list is empty
  is skipped. The list field itself must be in `select.fields`.
- `enrich.select.as` stores the response's collection (at `enrich.select.root`, with
  the same array/keyed-object rules as `select.root`) as a list on the item, under that
  key, instead of merging fields flatly.

```yaml
select:
  fields: [id, media]            # media: [{"id": 7}, {"id": 9}]
enrich:
  source:
    idField: "media[].id"
    url: https://api.example.com/v1/media
    query:
      ids: "[{media[].id}]"      # → ?ids=[7,9]
  select:
    as: images                   # → item["images"] = [{"url": ...}, {"url": ...}]
    fields: [url]
```

```html
{{range index . "images"}}<img src="{{index . "url"}}" alt="">{{end}}
``` `source.headers` follows the same `${VAR}`-only rule
as the base source. A single item's enrich fetch failing is logged and that item simply
keeps its base fields — it does not blank out the rest of the list.

## Operational notes

- **Server-side only.** The visitor's browser never talks to the upstream API directly —
  no consent gating needed for the data fetch itself, no CORS concerns, no layout shift.
  Only images referenced by the rendered fragment are loaded browser-side, from the host
  listed in `csp.imgSrc`.
- **Stale-while-error.** If fetches start failing, the last good fragment keeps being
  served for `staleWhileError` (default 24h) before the content key goes empty — a
  temporary upstream outage doesn't take down the page section.
- **Graceful shutdown.** Every plugin's background refresh loop is stopped as part of the
  server's normal shutdown sequence, alongside `Analytics.Close()`.
- **If a render template needs client-side JS, it must be an external, same-origin file
  — never an inline `<script>` in the template.** webhull's default CSP is
  `script-src 'self' [+ analytics host]`, with no `'unsafe-inline'` and no nonce. A
  `<script>` block emitted inline by a render template is silently dropped by the browser
  at runtime: no server-side check catches it (the HTML is well-formed, the fetch/select/
  render pipeline succeeds), and no exception surfaces to a script re-executed manually
  via devtools/CDP either — that bypasses the page's CSP entirely, which makes this class
  of bug look fixed in exactly the tooling most likely to be used to debug it. Ship the
  script as a companion file in the plugin directory and document, in the plugin's
  README, that consuming sites must copy it into their own static assets and reference it
  with `<script src="...">`.
