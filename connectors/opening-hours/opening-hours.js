/*
 * opening-hours.js — marks today in the opening hours table and writes today's state into the note
 * ("Closed today - public holiday (...)", "Closed today - <reason>"). Runs in the visitor's browser,
 * reads only the data-* attributes the three opening-hours connectors render, and writes text with
 * textContent. No inline script is needed, so the default content security policy allows it:
 *
 *   <script src="/assets/opening-hours.js" defer data-timezone="Europe/Berlin"></script>
 *
 * data-timezone (optional) is the business's time zone; without it the visitor's own is used.
 * Without JavaScript the server-rendered lists of upcoming closings and holidays are the fallback.
 */
(function (root) {
  "use strict";

  var DAYS = ["sun", "mon", "tue", "wed", "thu", "fri", "sat"];

  // todayIn returns {date: "YYYY-MM-DD", day: "mon"} for the instant `now` in the time zone `tz` ("" = local).
  function todayIn(now, tz) {
    var opts = { year: "numeric", month: "2-digit", day: "2-digit", weekday: "short" };
    if (tz) opts.timeZone = tz;
    var parts = {};
    new Intl.DateTimeFormat("en-CA", opts).formatToParts(now).forEach(function (p) { parts[p.type] = p.value; });
    return { date: parts.year + "-" + parts.month + "-" + parts.day, day: String(parts.weekday).slice(0, 3).toLowerCase() };
  }

  // decide returns {kind, ...} describing today:
  //   closing-closed {reason}, holiday-closed {name}, holiday-open {name, hours}, day-closed, or null (open as usual).
  // A closing period wins over a holiday, a holiday over the weekly hours (the same order as the server).
  function decide(today, closings, holidays, weekly) {
    for (var i = 0; i < closings.length; i++) {
      if (closings[i].from <= today.date && today.date <= closings[i].to) return { kind: "closing-closed", reason: closings[i].reason || "" };
    }
    for (var j = 0; j < holidays.length; j++) {
      if (holidays[j].date === today.date) {
        return holidays[j].open
          ? { kind: "holiday-open", name: holidays[j].name, hours: holidays[j].hours }
          : { kind: "holiday-closed", name: holidays[j].name };
      }
    }
    if (weekly[today.day] === false) return { kind: "day-closed" };
    return null;
  }

  function fill(tpl, vars) {
    return String(tpl).replace(/\{(\w+)\}/g, function (_, k) { return vars[k] === undefined ? "" : vars[k]; });
  }

  // noteText picks the text template from the note's data-text-* attributes; "" when there is nothing to say.
  function noteText(d, get) {
    if (!d) return "";
    switch (d.kind) {
      case "closing-closed":
        return d.reason ? fill(get("closed-closing"), { reason: d.reason }) : get("closed-closing-noreason");
      case "holiday-closed":
        return fill(get("closed-holiday"), { name: d.name });
      case "holiday-open":
        return fill(get("open-holiday"), { name: d.name, hours: d.hours });
      default:
        return get("closed-day");
    }
  }

  function run(doc) {
    var block = doc.querySelector("[data-opening-hours]");
    var script = doc.querySelector("script[src$='opening-hours.js']");
    var tz = (script && script.getAttribute("data-timezone")) || "";
    var today;
    try { today = todayIn(new Date(), tz); } catch (e) { today = todayIn(new Date(), ""); }

    var weekly = {};
    doc.querySelectorAll("[data-day]").forEach(function (row) {
      var day = row.getAttribute("data-day");
      weekly[day] = !row.querySelector(".opening-hours-closed");
      if (day === today.day) {
        row.classList.add("opening-hours-today");
        row.setAttribute("aria-current", "date");
      }
    });
    var closings = [];
    doc.querySelectorAll("[data-from][data-to]").forEach(function (li) {
      closings.push({ from: li.getAttribute("data-from"), to: li.getAttribute("data-to"), reason: li.getAttribute("data-reason") || "" });
    });
    var holidays = [];
    doc.querySelectorAll("[data-date]").forEach(function (li) {
      var date = li.getAttribute("data-date");
      if (date < today.date) { li.hidden = true; return; }
      var ranges = [];
      li.querySelectorAll(".opening-hours-range").forEach(function (r) { ranges.push(r.textContent); });
      var name = (li.textContent.split(":")[1] || "").split("–")[0].trim();
      holidays.push({ date: date, name: name, open: li.getAttribute("data-open") === "true", hours: ranges.join(", ") });
    });
    doc.querySelectorAll(".opening-hours-closings [data-to]").forEach(function (li) {
      if (li.getAttribute("data-to") < today.date) li.hidden = true;
    });

    var note = block && block.querySelector("[data-opening-hours-note]");
    if (!note) return;
    var text = noteText(decide(today, closings, holidays, weekly), function (k) { return note.getAttribute("data-text-" + k) || ""; });
    if (text) {
      note.textContent = text;
      note.hidden = false;
    }
  }

  if (typeof module !== "undefined" && module.exports) {
    module.exports = { todayIn: todayIn, decide: decide, noteText: noteText };
  } else if (root.document) {
    if (root.document.readyState === "loading") root.document.addEventListener("DOMContentLoaded", function () { run(root.document); });
    else run(root.document);
  }
})(typeof window !== "undefined" ? window : this);
