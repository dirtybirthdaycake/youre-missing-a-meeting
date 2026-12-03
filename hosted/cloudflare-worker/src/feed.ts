import { apply_free_busy } from "./freebusy";
import { parse_feed } from "./parse";
import type { Meeting, Settings } from "./settings";
import type { Fetcher } from "./send";

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
/** reexpand_after: re-expand recurrences this often even if the feed is unchanged. */
export const reexpand_after = 6 * HOUR;

/** FeedCache is what KV keeps per feed: the expanded schedule and validators. */
export interface FeedCache {
  url_hash: string;
  /** body_hash spots an unchanged feed from servers that send no validators. */
  body_hash: string;
  etag: string;
  last_modified: string;
  expanded_at: number;
  meetings: Meeting[];
}

export async function hash(s: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

/** horizon_ms is how far ahead the schedule is expanded. */
export function horizon_ms(s: Settings): number {
  return Math.max(2 * DAY, s.change_window_hours * HOUR + DAY);
}

export type FetchDecision = "skip" | "conditional" | "full";

/**
 * decide when to hit the feed: always on first use or after the URL
 * changes, a full fetch when the expansion is stale, otherwise a conditional
 * GET every fetch_interval minutes and every minute while a reminder is near.
 */
export function decide(cache: FeedCache | null, url_hash: string, now: number, s: Settings, next_fire: number): FetchDecision {
  if (cache === null || cache.url_hash !== url_hash) {
    return "full";
  }
  if (now - cache.expanded_at >= reexpand_after) {
    return "full";
  }
  const interval = s.fetch_interval_minutes * MINUTE;
  if (Math.floor(now / MINUTE) % s.fetch_interval_minutes === 0) {
    return "conditional";
  }
  if (next_fire - now <= interval) {
    return "conditional";
  }
  return "skip";
}

export interface FeedResult {
  meetings: Meeting[];
  /** cache: the new cache to store, or null when nothing changed. */
  cache: FeedCache | null;
  /** fetched: the feed answered (200 or 304) on this run. */
  fetched: boolean;
  error: string;
}

/**
 * load_feed returns the feed's meetings, from KV or the network. A failed
 * fetch falls back to the cached schedule.
 */
export async function load_feed(
  fetcher: Fetcher,
  url: string,
  authorization: string,
  idx: number,
  cache: FeedCache | null,
  now: number,
  s: Settings,
  next_fire: number,
): Promise<FeedResult> {
  const url_hash = await hash(url);
  const decision = decide(cache, url_hash, now, s, next_fire);
  const cached: Meeting[] = cache?.meetings ?? [];
  if (decision === "skip") {
    return { meetings: cached, cache: null, fetched: false, error: "" };
  }
  const headers: Record<string, string> = { "User-Agent": "ymm-cloudflare-worker" };
  if (authorization !== "") {
    headers.Authorization = authorization;
  }
  if (decision === "conditional" && cache !== null) {
    if (cache.etag !== "") {
      headers["If-None-Match"] = cache.etag;
    }
    if (cache.last_modified !== "") {
      headers["If-Modified-Since"] = cache.last_modified;
    }
  }
  let resp: Response;
  try {
    resp = await fetcher(url, { headers, signal: AbortSignal.timeout(20_000) });
  } catch (e) {
    return { meetings: cached, cache: null, fetched: false, error: `fetch: ${String(e)}` };
  }
  if (resp.status === 304) {
    return { meetings: cached, cache: null, fetched: true, error: "" };
  }
  if (!resp.ok) {
    return { meetings: cached, cache: null, fetched: false, error: `feed answered ${resp.status}` };
  }
  let meetings: Meeting[];
  let body_hash: string;
  try {
    const body = await resp.text();
    body_hash = await hash(body);
    // Same bytes and a fresh expansion: nothing to parse or write. KV's free
    // tier allows only 1,000 writes a day.
    if (decision === "conditional" && cache !== null && cache.body_hash === body_hash) {
      return { meetings: cached, cache: null, fetched: true, error: "" };
    }
    meetings = parse_feed(body, { timezone: s.timezone, from: now - DAY, until: now + horizon_ms(s) });
  } catch (e) {
    return { meetings: cached, cache: null, fetched: false, error: `parse: ${String(e)}` };
  }
  meetings = apply_free_busy(meetings, s, idx);
  return {
    meetings,
    fetched: true,
    error: "",
    cache: {
      url_hash,
      body_hash,
      etag: resp.headers.get("ETag") ?? "",
      last_modified: resp.headers.get("Last-Modified") ?? "",
      expanded_at: now,
      meetings,
    },
  };
}
