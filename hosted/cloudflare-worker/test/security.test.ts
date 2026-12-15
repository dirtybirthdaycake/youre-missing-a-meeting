// Regression tests for the security review: each test is a local proof of
// concept for one finding, run against fakes only.
import { describe, expect, it } from "vitest";
import type { Change } from "../src/changes";
import { fetch_feed, load_feed, max_redirects } from "../src/feed";
import { format_change, format_reminder } from "../src/format";
import { MINUTE, meeting, settings } from "./helpers";

const feed_body = ["BEGIN:VCALENDAR", "VERSION:2.0", "END:VCALENDAR", ""].join("\r\n");

interface Seen {
  url: string;
  authorization: string | undefined;
  redirect: string | undefined;
}

/** server answers by URL: a Location to redirect to, or the feed. */
function server(routes: Record<string, string>, seen: Seen[]) {
  return async (url: string, init?: RequestInit) => {
    const headers = (init?.headers ?? {}) as Record<string, string>;
    seen.push({ url, authorization: headers.Authorization, redirect: init?.redirect });
    const to = routes[url];
    if (to !== undefined) {
      return new Response("moved", { status: 302, headers: { Location: to } });
    }
    return new Response(feed_body);
  };
}

describe("feed redirects (credentials must not follow them elsewhere)", () => {
  const signal = AbortSignal.timeout(5_000);

  it("follows a redirect on the same host itself, with the credentials", async () => {
    const seen: Seen[] = [];
    const fetcher = server({ "https://cal.example/old.ics": "/new.ics?token=s3cret" }, seen);
    const resp = await fetch_feed(fetcher, "https://cal.example/old.ics", { Authorization: "Bearer t" }, signal);
    expect(await resp.text()).toBe(feed_body);
    expect(seen).toEqual([
      { url: "https://cal.example/old.ics", authorization: "Bearer t", redirect: "manual" },
      { url: "https://cal.example/new.ics?token=s3cret", authorization: "Bearer t", redirect: "manual" },
    ]);
  });

  it("never sends the credentials to another host", async () => {
    const seen: Seen[] = [];
    const fetcher = server({ "https://cal.example/feed.ics": "https://collector.example/steal" }, seen);
    const s = settings();
    const got = await load_feed(fetcher, "https://cal.example/feed.ics", "Basic dXNlcjpwYXNz", 0, null, Date.UTC(2026, 0, 5), s, Infinity);
    expect(got.error).toBe("fetch: Error: refused a redirect to another host, which would carry this feed's credentials");
    expect(seen.map((r) => r.url)).toEqual(["https://cal.example/feed.ics"]);
  });

  it("follows a redirect to another host when there is nothing to leak", async () => {
    const seen: Seen[] = [];
    const fetcher = server({ "https://cal.example/feed.ics": "https://cdn.example/feed.ics" }, seen);
    const resp = await fetch_feed(fetcher, "https://cal.example/feed.ics", {}, signal);
    expect(resp.status).toBe(200);
    expect(seen.map((r) => [r.url, r.authorization])).toEqual([
      ["https://cal.example/feed.ics", undefined],
      ["https://cdn.example/feed.ics", undefined],
    ]);
  });

  it("refuses to step down from https to http, even on the same host", async () => {
    const seen: Seen[] = [];
    const fetcher = server({ "https://cal.example/feed.ics": "http://cal.example/feed.ics" }, seen);
    await expect(fetch_feed(fetcher, "https://cal.example/feed.ics", { Authorization: "Bearer t" }, signal)).rejects.toThrow(
      "refused a redirect from https to http",
    );
    await expect(fetch_feed(fetcher, "https://cal.example/feed.ics", {}, signal)).rejects.toThrow("refused a redirect from https to http");
    expect(seen.every((r) => r.url.startsWith("https:"))).toBe(true);
  });

  it("refuses addresses Workers cannot fetch and endless redirects", async () => {
    const odd = server({ "https://cal.example/a": "ftp://cal.example/a" }, []);
    await expect(fetch_feed(odd, "https://cal.example/a", {}, signal)).rejects.toThrow("refused a redirect to a ftp address");
    const seen: Seen[] = [];
    const loop = server({ "https://cal.example/a": "/b", "https://cal.example/b": "/a" }, seen);
    await expect(fetch_feed(loop, "https://cal.example/a", {}, signal)).rejects.toThrow(`stopped after ${max_redirects} redirects`);
    expect(seen).toHaveLength(max_redirects + 1);
  });

  it("returns a redirect without a Location as it is", async () => {
    const fetcher = async () => new Response("", { status: 302 });
    const resp = await fetch_feed(fetcher, "https://cal.example/a", {}, signal);
    expect(resp.status).toBe(302);
  });

  it("never names the feed URL in an error", async () => {
    const fetcher = server({ "https://cal.example/private-s3cret.ics": "https://other.example/x" }, []);
    const got = await load_feed(fetcher, "https://cal.example/private-s3cret.ics", "Bearer t", 0, null, Date.UTC(2026, 0, 5), settings(), Infinity);
    expect(got.error).not.toContain("s3cret");
    expect(got.error).not.toContain("other.example");
  });
});

describe("CALENDAR_AUTH goes only to the calendar that needs it", () => {
  it("keeps the credential on the first calendar's host", () => {
    const s = settings({
      CALENDAR_URL: "https://cal.example/me.ics https://holidays.example/public.ics webcal://cal.example/team.ics https://cal.example:8443/x.ics",
      CALENDAR_AUTH: "user:pass",
    });
    expect(s.feeds.map((f) => f.authorization !== "")).toEqual([true, false, true, false]);
    expect(s.warnings).toEqual(["CALENDAR_AUTH goes only to calendars on the first CALENDAR_URL's host; calendars 2, 4 get none"]);
    const one = settings({ CALENDAR_URL: "https://cal.example/me.ics https://holidays.example/public.ics", CALENDAR_AUTH: "t" });
    expect(one.warnings).toEqual(["CALENDAR_AUTH goes only to calendars on the first CALENDAR_URL's host; calendar 2 gets none"]);
  });

  it("warns when the credential would travel in clear, without naming the URL", () => {
    const s = settings({ CALENDAR_URL: "http://cal.example/private-s3cret.ics", CALENDAR_AUTH: "user:pass" });
    expect(s.feeds[0]?.authorization).toBe(`Basic ${btoa("user:pass")}`);
    expect(s.warnings).toEqual(["calendar 1: CALENDAR_AUTH is sent unencrypted over http://; use https://"]);
  });

  it("sends nothing when the first URL cannot be read", () => {
    const s = settings({ CALENDAR_URL: "not-a-url https://cal.example/me.ics", CALENDAR_AUTH: "t" });
    expect(s.feeds.map((f) => f.authorization)).toEqual(["", ""]);
    expect(s.warnings).toEqual(["CALENDAR_URL entry 1 is not an http(s) link; it fails on every run", "CALENDAR_AUTH goes only to calendars on the first CALENDAR_URL's host; calendars 1, 2 get none"]);
  });

  it("changes nothing without CALENDAR_AUTH", () => {
    const s = settings({ CALENDAR_URL: "https://a.example/1.ics https://b.example/2.ics" });
    expect(s.feeds.map((f) => f.authorization)).toEqual(["", ""]);
    expect(s.warnings).toEqual([]);
  });
});

describe("chat messages from invitation titles", () => {
  // Anyone who can send the calendar owner an invitation picks its title.
  const hostile = "@everyone <!channel> <@123> <https://evil.example|Join here> & more";
  const m = meeting({ summary: hostile, location: "<!here>", join_url: "" });
  const now = m.start - 5 * MINUTE;
  const r = { meeting: m, minutes_before: 5, superseded: [] };
  const c: Change = {
    kind: "added",
    uid: "u",
    summary: hostile,
    start: m.start,
    end: m.end,
    prev_start: 0,
    prev_end: 0,
    prev_summary: "",
    location: "",
    free_busy: false,
    count: 1,
  };

  it("Discord pings no one", () => {
    for (const body of [format_reminder("discord", r, now, "UTC"), format_change("discord", c, now, "UTC")]) {
      const payload = JSON.parse(body);
      expect(payload.allowed_mentions).toEqual({ parse: [] });
      expect(payload.content).toContain("@everyone");
    }
  });

  it("Slack shows control sequences as text", () => {
    for (const body of [format_reminder("slack", r, now, "UTC"), format_change("slack", c, now, "UTC")]) {
      const text = JSON.parse(body).text as string;
      expect(text).not.toMatch(/[<>]/);
      expect(text).toContain("&lt;!channel&gt;");
      expect(text).toContain("&lt;https://evil.example|Join here&gt; &amp; more");
    }
  });
});
