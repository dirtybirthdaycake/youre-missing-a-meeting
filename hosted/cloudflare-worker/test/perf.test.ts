import { describe, expect, it } from "vitest";
import { parse_feed } from "../src/parse";
import { pending_reminders } from "../src/schedule";
import { DAY, ics, settings, vevent } from "./helpers";

// A feed of ~2k events over two years: mostly single meetings plus weekly
// series. The parse runs only when the feed changes; every other minute the
// Worker works from the cached expansion, which must stay cheap.
function big_feed(): string {
  const events: string[] = [];
  const base = Date.UTC(2025, 0, 1, 9);
  for (let i = 0; i < 1900; i++) {
    const s = new Date(base + Math.floor(i / 3) * DAY + (i % 3) * 3_600_000);
    const e = new Date(s.getTime() + 1_800_000);
    const f = (d: Date) => d.toISOString().replace(/[-:]/g, "").replace(/\.\d{3}/, "");
    events.push(vevent([`UID:e${i}@perf`, `SUMMARY:Meeting ${i}`, `DTSTART:${f(s)}`, `DTEND:${f(e)}`]));
  }
  for (let i = 0; i < 100; i++) {
    events.push(
      vevent([`UID:r${i}@perf`, `SUMMARY:Series ${i}`, "DTSTART:20250106T090000Z", "DTEND:20250106T093000Z", "RRULE:FREQ=WEEKLY"]),
    );
  }
  return ics(events);
}

describe("performance", () => {
  it("expands a 2k-event feed and checks reminders quickly", () => {
    const feed = big_feed();
    const now = Date.UTC(2026, 0, 5, 8);
    const opts = { timezone: "UTC", from: now - DAY, until: now + 2 * DAY };
    const median = (f: () => void) => {
      const runs: number[] = [];
      for (let i = 0; i < 7; i++) {
        const t = performance.now();
        f();
        runs.push(performance.now() - t);
      }
      runs.sort((a, b) => a - b);
      return runs[3] as number;
    };
    const meetings = parse_feed(feed, opts);
    const parse_ms = median(() => parse_feed(feed, opts));
    const cached = JSON.stringify(meetings);
    const s = settings();
    const tick_ms = median(() => pending_reminders(JSON.parse(cached), now, s, () => false));

    console.log(`parse ${parse_ms.toFixed(1)} ms, cached tick ${tick_ms.toFixed(2)} ms, ${meetings.length} meetings`);
    expect(meetings.length).toBeGreaterThan(0);
    // The per-minute path is well inside the free tier's 10 ms. A full parse
    // (only when the feed changes, or every few hours) measures about 9 ms
    // warm on a laptop; the bound here leaves room for slow CI machines and
    // coverage instrumentation.
    expect(tick_ms).toBeLessThan(10);
    expect(parse_ms).toBeLessThan(60);
  });
});
