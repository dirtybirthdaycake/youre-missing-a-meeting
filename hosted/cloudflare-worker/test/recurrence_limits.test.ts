// Recurrence rules come from whoever sends the calendar owner an invitation.
// These are local proofs of concept for rules that used to hang the Worker
// (every run, until Cloudflare stopped it) or fail the whole feed.
import { describe, expect, it } from "vitest";
import { load_feed } from "../src/feed";
import { FeedTooComplex, parse_feed } from "../src/parse";
import { DAY, ics, meeting, settings, vevent } from "./helpers";

const now = Date.UTC(2026, 11, 10, 8);
const window = { timezone: "UTC", from: now - DAY, until: now + 2 * DAY };

function series(uid: string, start: string, rule: string): string {
  return vevent([`UID:${uid}`, `SUMMARY:${uid}`, `DTSTART:${start}`, "DURATION:PT30M", `RRULE:${rule}`]);
}

/** standup is a real daily series: 4 occurrences in the window. */
const standup = series("standup", "20260105T090000Z", "FREQ=DAILY");

function uids(feed: string): string[] {
  return parse_feed(feed, window).map((m) => m.uid);
}

function timed<T>(f: () => T): { value: T; ms: number } {
  const t = performance.now();
  const value = f();
  return { value, ms: performance.now() - t };
}

describe("recurrence rules that never match", () => {
  const cases: [string, string][] = [
    ["FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30", "20260101T090000Z"],
    ["FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30", "00010101T090000Z"],
    ["FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30", "20261201T090000Z"],
    ["FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30", "00010101T090000Z"],
    ["FREQ=HOURLY;BYMONTH=2;BYMONTHDAY=30;BYSETPOS=2", "00010101T000000Z"],
    ["FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=30;BYDAY=MO,TU,WE,TH,FR,SA,SU", "00010101T090000Z"],
    ["FREQ=YEARLY;BYMONTH=1,2,3,4,5,6,7,8,9,10,11,12;BYWEEKNO=1,2,3", "00010101T090000Z"],
    ["FREQ=WEEKLY;BYDAY=MO;BYMONTH=2;BYHOUR=1,2,3,4,5;BYMINUTE=1,2,3,4,5,6,7,8,9,10", "00010101T090000Z"],
  ];
  for (const [rule, start] of cases) {
    // The time limit is past the bound asserted inside, so a slow run fails on the bound.
    it(`${rule} from ${start.slice(0, 4)} stops and leaves the feed working`, { timeout: 20_000 }, () => {
      const { value, ms } = timed(() => uids(ics([series("bad", start, rule), standup])));
      expect(value).toEqual(["standup", "standup", "standup"]);
      // It used to spin for good. Bounded work stays well under a second;
      // the bound here leaves room for slow CI machines and coverage.
      expect(ms).toBeLessThan(5_000);
    });
  }

  it("stops a rule past the window at once", () => {
    const { ms } = timed(() => uids(ics([series("bad", "20261201T090000Z", "FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30")])));
    expect(ms).toBeLessThan(500);
  });
});

describe("rules ical.js refuses", () => {
  // Each of these threw out of parse_feed, so one invitation froze the
  // schedule at its last good copy. They now read as single events.
  for (const rule of ["FREQ=MONTHLY;BYYEARDAY=1", "FREQ=WEEKLY;BYMONTHDAY=1", "FREQ=DAILY;BYYEARDAY=1", "FREQ=MONTHLY;BYDAY=6MO"]) {
    it(`${rule} reads as a single event`, () => {
      const got = parse_feed(ics([series("odd", "20261210T120000Z", rule), standup]), window);
      expect(got.map((m) => m.uid).sort()).toEqual(["odd", "standup", "standup", "standup"]);
      expect(got.find((m) => m.uid === "odd")?.start).toBe(Date.UTC(2026, 11, 10, 12));
    });
  }

  it("drops a refused rule's single event outside the window", () => {
    expect(uids(ics([series("odd", "20250310T120000Z", "FREQ=MONTHLY;BYYEARDAY=1"), standup]))).toEqual(["standup", "standup", "standup"]);
  });

  it("reads a rule with more than 128 values as a single event", () => {
    const all = (n: number) => Array.from({ length: n }, (_, i) => i).join(",");
    const rule = `FREQ=MINUTELY;BYHOUR=${all(24)};BYMINUTE=${all(60)};BYSECOND=${all(60)}`;
    const got = parse_feed(ics([series("dense", "20261210T120000Z", rule)]), window);
    expect(got.map((m) => m.start)).toEqual([Date.UTC(2026, 11, 10, 12)]);
  });
});

describe("costly rules", () => {
  it("a huge INTERVAL ends its own series, not the feed", () => {
    const rule = "FREQ=DAILY;INTERVAL=99999999999999999999999";
    const got = parse_feed(ics([series("far", "20261210T120000Z", rule), standup]), window);
    expect(got.map((m) => m.uid).sort()).toEqual(["far", "standup", "standup", "standup"]);
  });

  it("fails a feed of many costly series, and the Worker keeps its cached schedule", async () => {
    // Each series asks for more steps than it may spend, so each takes its
    // whole allowance from the feed at once: the feed runs out without the
    // seconds of real work that rules never matching would take.
    const events: string[] = [];
    for (let i = 0; i < 10; i++) {
      events.push(series(`costly${i}`, "20261210T120000Z", "FREQ=DAILY;INTERVAL=99999999999999999999999"));
    }
    const feed = ics([...events, standup]);
    expect(() => parse_feed(feed, window)).toThrow(FeedTooComplex);
    const cached = [meeting()];
    const got = await load_feed(async () => new Response(feed), "https://cal.example/feed.ics", "", 0, {
      url_hash: "",
      body_hash: "",
      etag: "",
      last_modified: "",
      expanded_at: now,
      meetings: cached,
    }, now, settings(), Infinity);
    expect(got.error).toBe("parse: Error: the feed's recurring events are too many or too costly to expand");
    expect(got.meetings).toEqual(cached);
  });
});

describe("real series are unchanged", () => {
  it("keeps decades-old monthly and yearly series", () => {
    const feed = ics([
      series("last-weekday", "20000131T090000Z", "FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1"),
      series("second-tuesday", "20000111T090000Z", "FREQ=MONTHLY;BYDAY=2TU"),
      series("birthday", "19501211T090000Z", "FREQ=YEARLY"),
      series("outlook-birthday", "19501211T100000Z", "FREQ=YEARLY;BYMONTH=12;BYMONTHDAY=11"),
      series("january", "19900101T090000Z", "FREQ=DAILY;BYMONTH=1,12"),
    ]);
    const nov = { ...window, from: Date.UTC(2026, 10, 29), until: Date.UTC(2026, 11, 12) };
    const got = parse_feed(feed, nov).map((m) => `${m.uid} ${new Date(m.start).toISOString().slice(0, 10)}`);
    expect(got).toContain("last-weekday 2026-11-30");
    expect(got).toContain("second-tuesday 2026-12-08");
    expect(got).toContain("birthday 2026-12-11");
    expect(got).toContain("outlook-birthday 2026-12-11");
    expect(got.filter((g) => g.startsWith("january"))).toHaveLength(11);
  });

  it("parses a feed of 300 yearly series", () => {
    const events: string[] = [];
    for (let i = 0; i < 300; i++) {
      events.push(series(`b${i}`, "19501211T090000Z", "FREQ=YEARLY"));
    }
    expect(parse_feed(ics(events), window)).toHaveLength(300);
  });
});
