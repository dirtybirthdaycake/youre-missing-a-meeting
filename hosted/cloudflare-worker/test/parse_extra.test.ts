import ICAL from "ical.js";
import { describe, expect, it } from "vitest";
import { clip_text, extract_conference_url, extract_url, fast_forward, max_text_chars, max_url_chars, parse_feed } from "../src/parse";
import { ShowAs } from "../src/settings";
import { DAY, ics, vevent } from "./helpers";

const wide = { timezone: "UTC", from: Date.UTC(2023, 0, 1), until: Date.UTC(2027, 11, 31) };

describe("line reader", () => {
  it("unfolds, unescapes and skips nested components and junk", () => {
    const feed = [
      "BEGIN:VCALENDAR",
      "BEGIN:VEVENT",
      "UID:x",
      "SUMMARY:Plan\\, review\; ship\\nnow \\\\ done",
      "DESCRIPTION:Long text that",
      "  continues on the next line",
      "not a property line",
      "DTSTART:20240301T100000Z",
      "BEGIN:VALARM",
      "SUMMARY:Alarm text",
      "END:VALARM",
      'LOCATION;X-NOTE="a:b":Room 1',
      "END:VEVENT",
      "END:VCALENDAR",
    ].join("\r\n");
    const [m] = parse_feed(feed, wide);
    expect(m?.summary).toBe("Plan, review; ship\nnow \\ done");
    expect(m?.location).toBe("Room 1");
    expect(m?.placeholder).toBe(false);
  });

  it("rejects non-calendars and bad dates", () => {
    expect(() => parse_feed("<html></html>", wide)).toThrow(/iCalendar/);
    const feed = ics([vevent(["UID:bad", "DTSTART:2024-03-01"])]);
    expect(parse_feed(feed, wide)).toEqual([]);
  });

  it("ignores malformed links and unreadable rules", () => {
    const feed = ics([
      vevent(["UID:a", "SUMMARY:A", "DTSTART:20240301T100000Z", "LOCATION:https://[broken"]),
      vevent(["UID:b", "SUMMARY:B", "DTSTART:20240302T100000Z", "RRULE:FREQ=NOPE;INTERVAL=x"]),
      vevent(["UID:c", "SUMMARY:C", "DTSTART:20240303T100000Z", "TRANSP:OPAQUE", "X-MICROSOFT-CDO-BUSYSTATUS:FREE"]),
    ]);
    const got = parse_feed(feed, wide);
    expect(got.find((m) => m.uid === "a")?.join_url).toBe("");
    expect(got.filter((m) => m.uid === "b").length).toBeGreaterThanOrEqual(1);
    expect(got.find((m) => m.uid === "c")?.show_as).toBe(ShowAs.Free);
  });

  it("drops lone overrides far from the window", () => {
    const feed = ics([
      vevent(["UID:o", "SUMMARY:O", "RECURRENCE-ID:20200101T100000Z", "DTSTART:20200102T100000Z"]),
    ]);
    expect(parse_feed(feed, wide)).toEqual([]);
  });
});

describe("fast_forward", () => {
  const w = { year: 2020, month: 1, day: 7, hour: 9, minute: 0, second: 0 }; // a Tuesday
  const from = Date.UTC(2026, 2, 2);

  it("leaves rules it cannot shift alone", () => {
    for (const r of ["FREQ=WEEKLY;COUNT=500", "FREQ=MONTHLY", "FREQ=WEEKLY;BYMONTH=1"]) {
      expect(fast_forward(ICAL.Recur.fromString(r), w, from), r).toEqual({ wall: w, skip_first: false });
    }
    const recent = { ...w, year: 2026, month: 3 };
    expect(fast_forward(ICAL.Recur.fromString("FREQ=DAILY"), recent, from).wall).toBe(recent);
  });

  it("moves by whole periods and flags an off-grid start", () => {
    const daily = fast_forward(ICAL.Recur.fromString("FREQ=DAILY;INTERVAL=2"), w, from);
    expect(daily.skip_first).toBe(false);
    expect(Date.UTC(daily.wall.year, daily.wall.month - 1, daily.wall.day) % (2 * DAY)).toBe(Date.UTC(2020, 0, 7) % (2 * DAY));
    const off_grid = fast_forward(ICAL.Recur.fromString("FREQ=WEEKLY;BYDAY=MO,WE"), w, from);
    expect(off_grid.skip_first).toBe(true);
    expect(fast_forward(ICAL.Recur.fromString("FREQ=WEEKLY;BYDAY=TU"), w, from).skip_first).toBe(false);
  });

  it("gives the same occurrences as stepping from the original start", () => {
    for (const rule of ["FREQ=WEEKLY;BYDAY=MO,WE", "FREQ=WEEKLY;INTERVAL=2", "FREQ=DAILY;INTERVAL=3", "FREQ=WEEKLY;BYDAY=TU,FR;UNTIL=20270101T000000Z"]) {
      const feed = ics([
        vevent(["UID:r", "SUMMARY:R", "DTSTART;TZID=America/Chicago:20200107T090000", "DTEND;TZID=America/Chicago:20200107T093000", `RRULE:${rule}`]),
      ]);
      const window = { timezone: "UTC", from, until: from + 21 * DAY };
      const fast = parse_feed(feed, window).map((m) => m.start);
      // Step the slow way with ical.js alone.
      const it = ICAL.Recur.fromString(rule).iterator(
        new ICAL.Time({ year: 2020, month: 1, day: 7, hour: 9, minute: 0, second: 0, isDate: false }, ICAL.Timezone.localTimezone),
      );
      const slow: number[] = [];
      for (let next = it.next(); next; next = it.next()) {
        const chicago = Date.UTC(next.year, next.month - 1, next.day, next.hour, next.minute) + offset_hours(next) * 3_600_000;
        if (chicago > window.until) {
          break;
        }
        if (chicago + 30 * 60_000 >= window.from) {
          slow.push(chicago);
        }
      }
      expect(fast, rule).toEqual(slow);
      expect(fast.length, rule).toBeGreaterThan(0);
    }
  });
});

// America/Chicago is UTC-6 in winter and UTC-5 from the second Sunday of March.
function offset_hours(t: ICAL.Time): number {
  if (t.year === 2026 && (t.month > 3 || (t.month === 3 && t.day >= 8))) {
    return 5;
  }
  return 6;
}

describe("URL property", () => {
  it("is a join link only when it is an http(s) link", () => {
    const feed = ics([
      vevent(["UID:js", "SUMMARY:Script", "DTSTART:20240301T100000Z", "URL:javascript:alert(1)"]),
      vevent(["UID:web", "SUMMARY:Web", "DTSTART:20240302T100000Z", "URL:https://example.com/join"]),
    ]);
    const by_uid = new Map(parse_feed(feed, wide).map((m) => [m.uid, m]));
    expect(by_uid.get("js")?.join_url).toBe("");
    expect(by_uid.get("web")?.join_url).toBe("https://example.com/join");
  });
});

describe("long text", () => {
  // Anyone who can send an invitation picks the title; Discord refuses
  // messages over 2,000 characters, so every reminder for it failed.
  it("clips the title and location but still finds the join link", () => {
    const long = "Quarterly planning ".repeat(10000);
    const feed = ics([vevent([`SUMMARY:${long}`, "DTSTART:20240301T100000Z", `LOCATION:${long}https://zoom.us/j/123`])]);
    const [m] = parse_feed(feed, wide);
    expect(Array.from(m?.summary ?? "")).toHaveLength(max_text_chars);
    expect(m?.summary.endsWith("…")).toBe(true);
    expect(Array.from(m?.location ?? "")).toHaveLength(max_text_chars);
    expect(m?.join_url).toBe("https://zoom.us/j/123");
    expect(m?.uid.length).toBeGreaterThan(long.length);
  });

  it("counts code points, not UTF-16 units", () => {
    expect(clip_text("")).toBe("");
    const astral = "𝒜".repeat(max_text_chars); // 2,048 UTF-16 units
    expect(clip_text(astral)).toBe(astral);
    expect(clip_text("a".repeat(max_text_chars + 1))).toBe(`${"a".repeat(max_text_chars - 1)}…`);
  });
});

describe("long links", () => {
  it("skips a join link too long for a chat message, and clips the organizer", () => {
    const huge = `https://zoom.us/j/1?pwd=${"a".repeat(max_url_chars)}`;
    expect(extract_url(`${huge} https://example.com/ok`)).toBe("https://example.com/ok");
    expect(extract_conference_url(`${huge} https://teams.microsoft.com/l/1`)).toBe("https://teams.microsoft.com/l/1");
    const at_limit = `https://zoom.us/j/${"1".repeat(max_url_chars - 18)}`;
    expect(at_limit).toHaveLength(max_url_chars);
    expect(extract_url(at_limit)).toBe(at_limit);
    const feed = ics([vevent(["SUMMARY:x", "DTSTART:20240301T100000Z", `ORGANIZER:mailto:${"o".repeat(5000)}@example.com`, `LOCATION:${huge}`])]);
    const [m] = parse_feed(feed, wide);
    expect(m?.join_url).toBe("");
    expect(Array.from(m?.organizer ?? "")).toHaveLength(max_text_chars);
  });
});
