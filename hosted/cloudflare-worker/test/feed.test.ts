import { describe, expect, it } from "vitest";
import { type FeedCache, decide, hash, horizon_ms, load_feed, max_feed_bytes, read_capped, reexpand_after } from "../src/feed";
import { DAY, HOUR, MINUTE, fixture, meeting, settings } from "./helpers";

const s = settings();
// A minute that is not a multiple of the 5-minute interval.
const now = Date.UTC(2025, 11, 7, 9, 1);

async function cache(over: Partial<FeedCache> = {}): Promise<FeedCache> {
  return {
    url_hash: await hash("https://cal.example/feed.ics"),
    body_hash: "",
    etag: '"v1"',
    last_modified: "Mon, 01 Dec 2025 00:00:00 GMT",
    expanded_at: now - MINUTE,
    meetings: [meeting()],
    ...over,
  };
}

describe("decide", () => {
  it("fetches fully on first use, URL change and stale expansion", async () => {
    const h = await hash("https://cal.example/feed.ics");
    expect(decide(null, h, now, s, Infinity)).toBe("full");
    expect(decide(await cache(), "other", now, s, Infinity)).toBe("full");
    expect(decide(await cache({ expanded_at: now - reexpand_after }), h, now, s, Infinity)).toBe("full");
  });

  it("polls on the interval and when a reminder is near", async () => {
    const h = await hash("https://cal.example/feed.ics");
    const c = await cache();
    expect(decide(c, h, now, s, Infinity)).toBe("skip");
    expect(decide(c, h, now + 4 * MINUTE, s, Infinity)).toBe("conditional");
    expect(decide(c, h, now, s, now + 3 * MINUTE)).toBe("conditional");
  });

  it("looks far enough ahead for change alerts", () => {
    expect(horizon_ms(s)).toBe(2 * DAY);
    expect(horizon_ms(settings({ CHANGE_WINDOW_HOURS: "72" }))).toBe(72 * HOUR + DAY);
  });
});

describe("load_feed", () => {
  const url = "https://cal.example/feed.ics";

  it("parses a fresh feed and keeps its validators", async () => {
    let seen: RequestInit | undefined;
    const fetcher = async (_u: string, init?: RequestInit) => {
      seen = init;
      return new Response(fixture("recurring_weekly.ics"), {
        headers: { ETag: '"v2"', "Last-Modified": "Tue, 02 Dec 2025 00:00:00 GMT" },
      });
    };
    const got = await load_feed(fetcher, url, "Bearer t", 0, null, now, s, Infinity);
    expect(got.error).toBe("");
    expect(got.fetched).toBe(true);
    expect(got.meetings.map((m) => m.start)).toEqual([Date.UTC(2025, 11, 8, 10)]);
    expect(got.cache?.etag).toBe('"v2"');
    expect(got.cache?.last_modified).toBe("Tue, 02 Dec 2025 00:00:00 GMT");
    const headers = seen?.headers as Record<string, string>;
    expect(headers.Authorization).toBe("Bearer t");
    expect(headers["If-None-Match"]).toBeUndefined();
  });

  it("sends validators and reuses the cache on 304", async () => {
    let headers: Record<string, string> = {};
    const fetcher = async (_u: string, init?: RequestInit) => {
      headers = init?.headers as Record<string, string>;
      return new Response(null, { status: 304 });
    };
    const c = await cache();
    const got = await load_feed(fetcher, url, "", 0, c, now + 4 * MINUTE, s, Infinity);
    expect(headers["If-None-Match"]).toBe('"v1"');
    expect(headers["If-Modified-Since"]).toBe(c.last_modified);
    expect(headers.Authorization).toBeUndefined();
    expect(got).toEqual({ meetings: c.meetings, expanded_at: c.expanded_at, cache: null, fetched: true, error: "" });
  });

  it("skips the network between polls", async () => {
    const fetcher = async () => {
      throw new Error("must not fetch");
    };
    const c = await cache({ etag: "", last_modified: "" });
    const got = await load_feed(fetcher, url, "", 0, c, now, s, Infinity);
    expect(got.fetched).toBe(false);
    expect(got.meetings).toEqual(c.meetings);
  });

  it("falls back to the cache on errors", async () => {
    const c = await cache({ etag: "", last_modified: "" });
    const at = now + 4 * MINUTE;
    const thrown = await load_feed(async () => Promise.reject(new Error("down")), url, "", 0, c, at, s, Infinity);
    expect(thrown.error).toMatch(/down/);
    expect(thrown.meetings).toEqual(c.meetings);
    const status = await load_feed(async () => new Response("", { status: 404 }), url, "", 0, c, at, s, Infinity);
    expect(status.error).toMatch(/404/);
    const garbage = await load_feed(async () => new Response("not a calendar"), url, "", 0, c, at, s, Infinity);
    expect(garbage.error).toMatch(/parse/);
    expect(garbage.meetings).toEqual(c.meetings);
  });

  it("does not rewrite an unchanged feed without validators", async () => {
    const body = fixture("basic.ics");
    const c = await cache({ etag: "", last_modified: "", body_hash: await hash(body) });
    const got = await load_feed(async () => new Response(body), url, "", 0, c, now + 4 * MINUTE, s, Infinity);
    expect(got).toEqual({ meetings: c.meetings, expanded_at: c.expanded_at, cache: null, fetched: true, error: "" });
  });

  it("turns free/busy feeds into blocks", async () => {
    const fetcher = async () => new Response(fixture("freebusy_google.ics"));
    const got = await load_feed(fetcher, url, "", 2, null, Date.UTC(2026, 11, 8, 9), s, Infinity);
    expect(got.meetings).toHaveLength(3);
    expect(got.meetings[0]?.summary).toBe("Busy block on Calendar 3");
  });

  it("refuses a feed over 10 MB by Content-Length and keeps the cache", async () => {
    const c = await cache({ etag: "", last_modified: "" });
    let cancelled = false;
    const body = new ReadableStream<Uint8Array>({
      pull(ctl) {
        ctl.enqueue(new TextEncoder().encode("BEGIN:VCALENDAR\r\n"));
      },
      cancel() {
        cancelled = true;
      },
    });
    const fetcher = async () => new Response(body, { headers: { "Content-Length": String(max_feed_bytes + 1) } });
    const got = await load_feed(fetcher, url, "", 0, c, now + 4 * MINUTE, s, Infinity);
    expect(got).toEqual({ meetings: c.meetings, expanded_at: c.expanded_at, cache: null, fetched: false, error: "feed is larger than 10 MB" });
    expect(cancelled).toBe(true);
  });

  it("refuses an endless feed while streaming and keeps the cache", async () => {
    const c = await cache({ etag: "", last_modified: "" });
    const chunk = new Uint8Array(1024 * 1024).fill(65);
    let sent = 0;
    const body = new ReadableStream<Uint8Array>({
      pull(ctl) {
        sent += chunk.byteLength;
        ctl.enqueue(chunk);
      },
    });
    const got = await load_feed(async () => new Response(body), url, "", 0, c, now + 4 * MINUTE, s, Infinity);
    expect(got).toEqual({ meetings: c.meetings, expanded_at: c.expanded_at, cache: null, fetched: false, error: "feed is larger than 10 MB" });
    expect(sent).toBeLessThanOrEqual(max_feed_bytes + 2 * chunk.byteLength);
  });

  it("reports a body that fails mid-read", async () => {
    const c = await cache({ etag: "", last_modified: "" });
    const body = new ReadableStream<Uint8Array>({
      pull(ctl) {
        ctl.error(new Error("reset"));
      },
    });
    const got = await load_feed(async () => new Response(body), url, "", 0, c, now + 4 * MINUTE, s, Infinity);
    expect(got.error).toMatch(/^read: .*reset/);
    expect(got.meetings).toEqual(c.meetings);
  });
});

describe("read_capped", () => {
  it("reads bodies up to the limit, including multi-byte text split across chunks", async () => {
    const bytes = new TextEncoder().encode("caf\u00e9");
    const body = new ReadableStream<Uint8Array>({
      start(ctl) {
        ctl.enqueue(bytes.slice(0, 4));
        ctl.enqueue(bytes.slice(4));
        ctl.close();
      },
    });
    expect(await read_capped(new Response(body), bytes.byteLength)).toBe("caf\u00e9");
    expect(await read_capped(new Response(null))).toBe("");
    await expect(read_capped(new Response("12345"), 4)).rejects.toThrow(/larger than/);
  });
});
