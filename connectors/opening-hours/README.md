# opening-hours connector

Shows the weekly opening hours and the closing periods (holidays, company vacations) of a
business on a webhull site, read from a public JSON endpoint. The business maintains the
hours once in the system that serves the endpoint; nobody edits the website by hand.

Two connectors read the same URL:

- `opening-hours/` renders the weekly table into the content key `hours`.
- `opening-hours-closings/` renders the closing periods into the content key `closings`
  (an empty fragment when there are none).

## Setup

1. Copy both directories into your site's `pluginsDir`, e.g. `site/plugins/opening-hours/`
   and `site/plugins/opening-hours-closings/`.
2. Set the env var `HOURS_URL` to the endpoint (never needs a secret; it is public data).
3. In both `plugin.yaml` files set `render.into.page` to the `id` of the page that shows
   the hours.
4. Use the fragments in that page: `<!-- plugin: hours -->` and `<!-- plugin: closings -->`
   in a raw-body page, or `data.Content("hours")` / `data.HasContent("closings")` from a
   template. Translate the day labels in `hours.tmpl.html` and adjust the date layout in
   `closings.tmpl.html`.

The fetch runs in the background (default every 15 minutes) and the last good document is
kept for 7 days if the endpoint is down, so a visitor never waits for it and an outage does
not empty the page.

## Document format (version 1)

```json
{
  "version": 1,
  "timeZone": "Europe/Berlin",
  "weekly": [
    {"day": "mon", "open": true,  "intervals": [{"from": "08:00", "to": "12:00"}, {"from": "13:00", "to": "17:00"}]},
    {"day": "tue", "open": false, "intervals": []}
  ],
  "closings": [
    {"from": "2026-12-24", "to": "2027-01-02", "reason": "Company vacation"}
  ]
}
```

- `weekly` lists seven days, Monday first (`mon` ... `sun`). `intervals` are local times in
  `timeZone`; `24:00` is the end of the day.
- `closings` are whole days, first and last day inclusive, ISO dates, periods that are over
  are left out.
- Fields may be added in version 1; none is removed or renamed.
