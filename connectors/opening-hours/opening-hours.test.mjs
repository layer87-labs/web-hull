import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { test } from "node:test";

const { decide, noteText, todayIn } = createRequire(import.meta.url)("./opening-hours.js");

const texts = {
  "closed-closing": "Closed today - {reason}",
  "closed-closing-noreason": "Closed today",
  "closed-holiday": "Closed today - public holiday ({name})",
  "open-holiday": "Open today - public holiday ({name}): {hours}",
  "closed-day": "Closed today",
};
const get = (k) => texts[k];
const weekly = { mon: true, tue: true, wed: true, thu: true, fri: true, sat: false, sun: false };
const closings = [{ from: "2026-12-24", to: "2027-01-02", reason: "Company vacation" }];
const holidays = [
  { date: "2026-12-25", name: "1. Weihnachtstag", open: false, hours: "" },
  { date: "2026-12-26", name: "2. Weihnachtstag", open: true, hours: "10:00-14:00" },
  { date: "2027-05-06", name: "Christi Himmelfahrt", open: false, hours: "" },
];
const say = (date, day) => noteText(decide({ date, day }, closings, holidays, weekly), get);

test("a holiday outside a closing period says closed today with its name", () => {
  assert.equal(say("2027-05-06", "thu"), "Closed today - public holiday (Christi Himmelfahrt)");
});

test("a closing period wins over a holiday inside it and names its reason", () => {
  assert.equal(say("2026-12-25", "fri"), "Closed today - Company vacation");
});

test("a closing without a reason still says closed today", () => {
  assert.equal(noteText(decide({ date: "2027-03-05", day: "fri" }, [{ from: "2027-03-05", to: "2027-03-05", reason: "" }], [], weekly), get), "Closed today");
});

test("a holiday with own hours says open with the hours", () => {
  assert.equal(noteText(decide({ date: "2026-12-26", day: "sat" }, [], holidays, weekly), get), "Open today - public holiday (2. Weihnachtstag): 10:00-14:00");
});

test("a weekday without hours says closed today, an open day says nothing", () => {
  assert.equal(say("2027-01-09", "sat"), "Closed today");
  assert.equal(say("2027-01-11", "mon"), "");
});

test("today is read in the given time zone", () => {
  const instant = new Date("2026-12-24T23:30:00Z");
  assert.deepEqual(todayIn(instant, "Europe/Berlin"), { date: "2026-12-25", day: "fri" });
  assert.deepEqual(todayIn(instant, "America/New_York"), { date: "2026-12-24", day: "thu" });
});
