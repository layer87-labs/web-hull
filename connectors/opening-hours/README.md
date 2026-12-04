# opening-hours connector

Shows the weekly opening hours and the closing periods (holidays, company vacations) of a
business on a webhull site, read from a public JSON endpoint. The business maintains the
hours once in the system that serves the endpoint; nobody edits the website by hand.

Three connectors read the same URL:

- `opening-hours/` renders the weekly table into the content key `hours`.
- `opening-hours-closings/` renders the closing periods into the content key `closings`
  (an empty fragment when there are none).
- `opening-hours-holidays/` renders the public holidays of the next year, each with what
  applies (closed, or the hours) into the content key `holidays` (empty when there are none).

An optional script, `opening-hours/opening-hours.js`, marks today's row in the table and
writes today's state into a note, in the visitor's browser: "Closed today - public holiday
(New Year)", "Closed today - <reason of the closing period>", "Closed today" (a weekday without
hours) or, for a holiday with own hours, "Open today - public holiday (...): 10:00-14:00".
A closing period wins over a holiday, a holiday over the weekly hours. Without JavaScript the
server-rendered lists of upcoming closings and holidays are the fallback.

## Setup

1. Copy the directories you need into your site's `pluginsDir`, e.g.
   `site/plugins/opening-hours/`, `site/plugins/opening-hours-closings/` and
   `site/plugins/opening-hours-holidays/`.
2. Set the env var `HOURS_URL` to the endpoint (never needs a secret; it is public data).
3. In every `plugin.yaml` set `render.into.page` to the `id` of the page that shows the hours.
4. Use the fragments in that page: `<!-- plugin: hours -->`, `<!-- plugin: closings -->` and
   `<!-- plugin: holidays -->` in a raw-body page, or `data.Content("hours")` /
   `data.HasContent("closings")` from a template. Translate the day labels and the note texts
   (the `data-text-*` attributes) in `hours.tmpl.html`, the "Closed" label in
   `holidays.tmpl.html`, and adjust the date layout in `closings.tmpl.html` and
   `holidays.tmpl.html`.
5. Optional, for "closed today": copy `opening-hours.js` to the site's static assets and load it
   with an external script tag (the default content security policy has no inline script):
   `<script src="/assets/opening-hours.js" defer data-timezone="Europe/Berlin"></script>`.
   `data-timezone` is the business's time zone (default: the visitor's own). Style the row with
   the class `opening-hours-today` and the note `opening-hours-note`; the script writes text only
   (`textContent`) and reads nothing but the `data-*` attributes of the three fragments.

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
  ],
  "holidayMode": "closed",
  "holidayState": "BY",
  "holidays": [
    {"date": "2026-12-25", "name": "Christmas Day", "open": false, "intervals": []},
    {"date": "2026-12-26", "name": "Boxing Day", "open": true, "intervals": [{"from": "10:00", "to": "14:00"}]}
  ]
}
```

- `weekly` lists seven days, Monday first (`mon` ... `sun`). `intervals` are local times in
  `timeZone`; `24:00` is the end of the day.
- `closings` are whole days, first and last day inclusive, ISO dates, periods that are over
  are left out.
- `holidays` are the public holidays of the next 400 days, already resolved by the business's
  system (the website needs no holiday logic): `open` is false on a closed holiday, otherwise
  `intervals` are the hours on that day. `holidayMode` is `closed`, `open` or `custom`,
  `holidayState` the federal state they were computed for. Older documents without these
  fields still work: the holidays fragment is then empty.
- Fields may be added in version 1; none is removed or renamed.
