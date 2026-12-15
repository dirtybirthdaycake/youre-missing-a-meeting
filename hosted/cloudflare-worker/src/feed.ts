import { apply_free_busy } from "./freebusy";
import { parse_feed } from "./parse";
import type { Meeting, Settings } from "./settings";
import type { Fetcher } from "./send";

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
/** reexpand_after: re-expand recurrences this often even if the feed is unchanged. */
export const reexpand_after = 6 * HOUR;
/** max_feed_bytes: larger feeds are refused, as the desktop app does. */
export const max_feed_bytes = 10 * 1024 * 1024;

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

/**
 * horizon_ms is how far ahead the schedule is expanded: far enough for the
 * change window and for the earliest reminder, or a reminder set further
 * ahead than two days would only go out once the meeting came that close.
 */
export function horizon_ms(s: Settings): number {
  const earliest = Math.max(0, ...s.reminder_minutes) * MINUTE;
  return Math.max(2 * DAY, s.change_window_hours * HOUR + DAY, earliest + DAY);
}

/** FeedTooLarge marks a body over max_feed_bytes. */
export class FeedTooLarge extends Error {
  constructor() {
    super(`feed is larger than ${max_feed_bytes / (1024 * 1024)} MB`);
  }
}

/**
 * read_capped reads a response body as text, refusing it once it passes
 * max_bytes, by Content-Length up front or while streaming, so an endless
 * feed cannot exhaust the Worker's memory.
 */
export async function read_capped(resp: Response, max_bytes: number = max_feed_bytes): Promise<string> {
  const length = Number(resp.headers.get("Content-Length") ?? "");
  if (Number.isFinite(length) && length > max_bytes) {
    await resp.body?.cancel();
    throw new FeedTooLarge();
  }
  if (resp.body === null) {
    return "";
  }
  const reader = resp.body.getReader();
  const decoder = new TextDecoder();
  let total = 0;
  let text = "";
  for (;;) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    total += value.byteLength;
    if (total > max_bytes) {
      await reader.cancel();
      throw new FeedTooLarge();
    }
    text += decoder.decode(value, { stream: true });
  }
  return text + decoder.decode();
}

/** max_redirects: as the desktop app, stop after this many hops. */
export const max_redirects = 10;

const redirect_statuses = new Set([301, 302, 303, 307, 308]);

/**
 * fetch_feed fetches a feed and follows its redirects itself, by the desktop
 * app's rules (redirect.Check, #208): never from https to http, and never to
 * another host while the request carries credentials. Left to the runtime, a
 * redirect would carry CALENDAR_AUTH to whatever host the feed server names;
 * Workers drop it on cross-origin redirects only from compatibility date
 * 2025-09-01. Errors never name a URL: feed URLs carry tokens.
 */
export async function fetch_feed(fetcher: Fetcher, url: string, headers: Record<string, string>, signal: AbortSignal): Promise<Response> {
  const sensitive = headers.Authorization !== undefined;
  let current = new URL(url);
  for (let hop = 0; ; hop++) {
    const resp = await fetcher(current.toString(), { headers, signal, redirect: "manual" });
    const location = resp.headers.get("Location");
    if (!redirect_statuses.has(resp.status) || location === null) {
      return resp;
    }
    await resp.body?.cancel();
    if (hop >= max_redirects) {
      throw new Error(`stopped after ${max_redirects} redirects`);
    }
    const next = new URL(location, current);
    if (next.protocol !== "https:" && next.protocol !== "http:") {
      throw new Error(`refused a redirect to a ${next.protocol.replace(":", "")} address`);
    }
    if (current.protocol === "https:" && next.protocol !== "https:") {
      throw new Error("refused a redirect from https to http");
    }
    if (sensitive && next.host !== current.host) {
      throw new Error("refused a redirect to another host, which would carry this feed's credentials");
    }
    current = next;
  }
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
  /** expanded_at: when meetings were expanded, which sets how far ahead they reach. */
  expanded_at: number;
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
  const cached_at = cache?.expanded_at ?? now;
  if (decision === "skip") {
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: false, error: "" };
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
    resp = await fetch_feed(fetcher, url, headers, AbortSignal.timeout(20_000));
  } catch (e) {
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: false, error: `fetch: ${String(e)}` };
  }
  if (resp.status === 304) {
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: true, error: "" };
  }
  if (!resp.ok) {
    await resp.body?.cancel();
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: false, error: `feed answered ${resp.status}` };
  }
  let body: string;
  try {
    body = await read_capped(resp);
  } catch (e) {
    const msg = e instanceof FeedTooLarge ? e.message : `read: ${String(e)}`;
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: false, error: msg };
  }
  let meetings: Meeting[];
  let body_hash: string;
  try {
    body_hash = await hash(body);
    // Same bytes and a fresh expansion: nothing to parse or write. KV's free
    // tier allows only 1,000 writes a day.
    if (decision === "conditional" && cache !== null && cache.body_hash === body_hash) {
      return { meetings: cached, expanded_at: cached_at, cache: null, fetched: true, error: "" };
    }
    meetings = parse_feed(body, { timezone: s.timezone, from: now - DAY, until: now + horizon_ms(s) });
  } catch (e) {
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: false, error: `parse: ${String(e)}` };
  }
  meetings = apply_free_busy(meetings, s, idx);
  // New bytes, same meetings: Outlook stamps every copy of a feed, so its
  // bytes change on each fetch. Keep the stored expansion while it is fresh
  // rather than spend a KV write on every fetch.
  if (decision === "conditional" && cache !== null && JSON.stringify(meetings) === JSON.stringify(cache.meetings)) {
    return { meetings: cached, expanded_at: cached_at, cache: null, fetched: true, error: "" };
  }
  return {
    meetings,
    expanded_at: now,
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
