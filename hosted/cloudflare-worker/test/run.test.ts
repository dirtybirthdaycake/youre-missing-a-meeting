import { describe, expect, it } from "vitest";
import { horizon_ms } from "../src/feed";
import { run_once, sent_ttl } from "../src/run";
import { MINUTE, ics, make_env, meeting, settings, vevent } from "./helpers";

const start = Date.UTC(2026, 2, 2, 10);

function feed_with(lines: string[][]): string {
  return ics(lines.map((l) => vevent(l)));
}

const standup = ["UID:s@test", "SUMMARY:Standup", "DTSTART:20260302T100000Z", "DTEND:20260302T103000Z"];

interface Harness {
  feed: string;
  feed_status: number;
  hook_status: number;
  posts: { url: string; body: string }[];
}

function harness(feed: string): Harness & { fetcher: (u: string, i?: RequestInit) => Promise<Response> } {
  const h: Harness = { feed, feed_status: 200, hook_status: 200, posts: [] };
  return {
    ...h,
    get feed() {
      return h.feed;
    },
    set feed(v: string) {
      h.feed = v;
    },
    get posts() {
      return h.posts;
    },
    get hook_status() {
      return h.hook_status;
    },
    set hook_status(v: number) {
      h.hook_status = v;
    },
    fetcher: async (url: string, init?: RequestInit) => {
      if (url.startsWith("https://cal.example")) {
        return new Response(h.feed, { status: h.feed_status });
      }
      h.posts.push({ url, body: String(init?.body) });
      return new Response("", { status: h.hook_status });
    },
  };
}

const vars = {
  CALENDAR_URL: "https://cal.example/feed.ics",
  WEBHOOK_URL: "https://hooks.example/a",
  WEBHOOK_FORMAT: "json",
  REMINDER_MINUTES: "5,1",
};

describe("run_once", () => {
  it("needs a calendar and a webhook", async () => {
    const r = await run_once(make_env(), start, async () => new Response(""));
    expect(r.errors[0]).toMatch(/CALENDAR_URL/);
  });

  // Runs every minute against KV's 100,000 reads a day: a marker is read
  // only once its reminder's time has come, and never for a meeting that
  // gets no reminder.
  it("reads sent markers only for reminders that are due", async () => {
    const env = make_env({ ...vars, REMINDER_MINUTES: "1440,60,5" });
    const free = ["UID:f@test", "SUMMARY:Focus", "TRANSP:TRANSPARENT", "DTSTART:20260302T100000Z", "DTEND:20260302T110000Z"];
    const h = harness(feed_with([standup, free]));
    const markers = () => env.STATE.get_keys.filter((k) => k.startsWith("sent:"));
    await run_once(env, start - 2 * 60 * MINUTE, h.fetcher);
    // Only the day-ahead reminder of the standup has come; it is sent now.
    expect(markers()).toEqual([expect.stringMatching(/:1440$/)]);
    env.STATE.get_keys.length = 0;
    await run_once(env, start - 30 * MINUTE, h.fetcher);
    expect(markers()).toHaveLength(2);
    expect(markers().every((k) => !k.includes("f@test"))).toBe(true);
  });

  it("delivers each reminder exactly once", async () => {
    const env = make_env(vars);
    const h = harness(feed_with([standup]));
    expect((await run_once(env, start - 10 * MINUTE, h.fetcher)).reminders).toBe(0);
    const r = await run_once(env, start - 5 * MINUTE, h.fetcher);
    expect(r).toEqual({ reminders: 1, changes: 0, errors: [], warnings: [] });
    expect(JSON.parse(h.posts[0]?.body ?? "")).toMatchObject({ kind: "reminder", summary: "Standup", minutes_before: 5 });
    // A retry or overlapping run in the same minute sends nothing.
    expect((await run_once(env, start - 5 * MINUTE, h.fetcher)).reminders).toBe(0);
    expect((await run_once(env, start - MINUTE, h.fetcher)).reminders).toBe(1);
    expect((await run_once(env, start, h.fetcher)).reminders).toBe(0);
    expect(h.posts).toHaveLength(2);
  });

  it("fetches webcal:// and webcals:// feeds over https", async () => {
    for (const scheme of ["webcal", "WEBCALS"]) {
      const env = make_env({ ...vars, CALENDAR_URL: `${scheme}://cal.example/feed.ics` });
      const h = harness(feed_with([standup]));
      const r = await run_once(env, start - 5 * MINUTE, h.fetcher);
      expect(r).toEqual({ reminders: 1, changes: 0, errors: [], warnings: [] });
    }
  });

  it("retries when every webhook failed", async () => {
    const env = make_env(vars);
    const h = harness(feed_with([standup]));
    h.hook_status = 500;
    const failed = await run_once(env, start - 5 * MINUTE, h.fetcher);
    expect(failed.reminders).toBe(0);
    expect(failed.errors[0]).toMatch(/500/);
    h.hook_status = 200;
    expect((await run_once(env, start - 4 * MINUTE, h.fetcher)).reminders).toBe(1);
  });

  it("reports feed errors and keeps going", async () => {
    const env = make_env(vars);
    const r = await run_once(env, start, async (url) => {
      if (url.startsWith("https://cal.example")) {
        return new Response("", { status: 503 });
      }
      return new Response("");
    });
    expect(r.errors).toEqual(["calendar 1: feed answered 503"]);
  });

  it("sends change alerts once the baseline exists", async () => {
    const env = make_env({ ...vars, CHANGE_ALERTS: "true", FETCH_INTERVAL_MINUTES: "1" });
    const h = harness(feed_with([standup]));
    const first = start - 3 * 60 * MINUTE;
    expect((await run_once(env, first, h.fetcher)).changes).toBe(0);
    h.feed = feed_with([standup.map((l) => l.replace("T100000Z", "T110000Z").replace("T103000Z", "T113000Z"))]);
    // Force a full fetch by expiring the cached expansion.
    const cache = JSON.parse(env.STATE.data.get("feed:0") ?? "{}");
    cache.expanded_at = 0;
    env.STATE.data.set("feed:0", JSON.stringify(cache));
    const r = await run_once(env, first + MINUTE, h.fetcher);
    expect(r.changes).toBe(1);
    const body = JSON.parse(h.posts.at(-1)?.body ?? "");
    expect(body).toMatchObject({ kind: "change", change: "moved" });
    // Unchanged snapshot is not rewritten.
    const puts = env.STATE.puts;
    await run_once(env, first + 2 * MINUTE, h.fetcher);
    expect(env.STATE.puts).toBe(puts);
  });

  // Outlook stamps every copy of a feed (DTSTAMP), so each fetch is a new
  // expansion; the snapshot's reach must not turn each one into a KV write.
  it("does not rewrite the snapshot for a feed whose bytes change every fetch", async () => {
    const env = make_env({ ...vars, CHANGE_ALERTS: "true", FETCH_INTERVAL_MINUTES: "1" });
    const stamped = (n: number) => feed_with([[...standup, `DTSTAMP:20260301T0000${String(n).padStart(2, "0")}Z`]]);
    const h = harness(stamped(0));
    const first = start - 3 * 60 * MINUTE;
    await run_once(env, first, h.fetcher);
    const snap_puts = () => env.STATE.put_keys.filter((k) => k.startsWith("snapshot:")).length;
    const feed_puts = () => env.STATE.put_keys.filter((k) => k.startsWith("feed:")).length;
    const after_first = snap_puts();
    const feed_after_first = feed_puts();
    for (let i = 1; i <= 5; i++) {
      h.feed = stamped(i);
      await run_once(env, first + i * MINUTE, h.fetcher);
    }
    expect(snap_puts()).toBe(after_first);
    // Same meetings, new bytes: the feed cache is not rewritten either.
    expect(feed_puts()).toBe(feed_after_first);
    // A real change to a meeting is stored at once.
    h.feed = feed_with([[...standup.map((l) => l.replace("Standup", "Standup moved")), "DTSTAMP:20260301T000010Z"]]);
    await run_once(env, first + 10 * MINUTE, h.fetcher);
    expect(feed_puts()).toBe(feed_after_first + 1);
    expect(JSON.parse(env.STATE.data.get("feed:0") ?? "{}").meetings[0].summary).toBe("Standup moved");
    // Once the reach is six hours stale it is written again.
    const before_stale = snap_puts();
    h.feed = stamped(6);
    await run_once(env, first + 6 * 60 * MINUTE, h.fetcher);
    expect(snap_puts()).toBe(before_stale + 1);
  });

  // A daily series' next occurrence past the last snapshot's reach came
  // into the window after a day without a successful fetch, and was
  // reported as "New".
  it("does not report occurrences coming into reach as new", async () => {
    const env = make_env({ ...vars, CHANGE_ALERTS: "true", FETCH_INTERVAL_MINUTES: "1" });
    const h = harness(feed_with([[...standup, "RRULE:FREQ=DAILY"]]));
    const first = start - 3 * 60 * MINUTE; // 07:00, reach ends two days on
    expect((await run_once(env, first, h.fetcher)).changes).toBe(0);
    const snap = JSON.parse(env.STATE.data.get("snapshot:0") ?? "{}");
    expect(snap.until).toBe(first + horizon_ms(settings({ CHANGE_ALERTS: "true" })));
    // 30 hours on (an outage, or the Worker switched off), the window
    // reaches past the old reach and holds the 10:00 occurrence two days on.
    const later = first + 30 * 60 * MINUTE;
    const r = await run_once(env, later, h.fetcher);
    expect(r.errors).toEqual([]);
    expect(r.changes).toBe(0);
    // A real addition inside the old reach is still reported.
    h.feed = feed_with([[...standup, "RRULE:FREQ=DAILY"], ["UID:n@test", "SUMMARY:New one", "DTSTART:20260303T150000Z", "DTEND:20260303T153000Z"]]);
    const cache = JSON.parse(env.STATE.data.get("feed:0") ?? "{}");
    cache.expanded_at = 0;
    env.STATE.data.set("feed:0", JSON.stringify(cache));
    const r2 = await run_once(env, later + MINUTE, h.fetcher);
    expect(r2.changes).toBe(1);
    expect(JSON.parse(h.posts.at(-1)?.body ?? "")).toMatchObject({ kind: "change", change: "added" });
  });

  it("resets the change baseline when the feed URL changes", async () => {
    const env = make_env({ ...vars, CHANGE_ALERTS: "true" });
    const h = harness(feed_with([standup]));
    await run_once(env, start - 3 * 60 * MINUTE, h.fetcher);
    const other = make_env({ ...vars, CALENDAR_URL: "https://cal.example/other.ics", CHANGE_ALERTS: "true" });
    other.STATE.data = env.STATE.data;
    const r = await run_once(other, start - 3 * 60 * MINUTE + MINUTE, h.fetcher);
    expect(r.changes).toBe(0);
  });
});

describe("sent marks", () => {
  // A mark that expired while its reminder was still due sent it again: a
  // week-ahead reminder went out at 7, 4 and 1 days before the meeting.
  it("live until the meeting can no longer be due", async () => {
    const env = make_env({ ...vars, REMINDER_MINUTES: "10080" });
    const h = harness(feed_with([standup]));
    const now = start - 7 * 24 * 60 * MINUTE;
    const r = await run_once(env, now, h.fetcher);
    expect(r.reminders).toBe(1);
    const ttl = [...env.STATE.ttls.entries()].find(([k]) => k.startsWith("sent:"))?.[1] ?? 0;
    // Through the start, the late window (10 minutes) and a day of margin.
    expect(now + ttl * 1000).toBeGreaterThanOrEqual(start + 10 * MINUTE + 24 * 60 * MINUTE);
  });

  it("keep at least three days for reminders close to the start", () => {
    const s = settings(vars);
    const m = meeting({ start });
    expect(sent_ttl(m, start - 5 * MINUTE, s)).toBe(3 * 24 * 60 * 60);
  });
});

describe("horizon", () => {
  it("reaches the earliest reminder", () => {
    expect(horizon_ms(settings({ ...vars, REMINDER_MINUTES: "10080" }))).toBe(8 * 24 * 60 * MINUTE);
    expect(horizon_ms(settings(vars))).toBe(2 * 24 * 60 * MINUTE);
  });
});
