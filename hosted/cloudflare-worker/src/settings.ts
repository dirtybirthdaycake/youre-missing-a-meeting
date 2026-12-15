import { is_valid_zone } from "./time";

export type WebhookFormat = "ntfy" | "slack" | "discord" | "json";
export type FreeBusyMode = "auto" | "on" | "off";

export enum ShowAs {
  Busy = 0,
  Free = 1,
  Tentative = 2,
  OOF = 3,
  WorkingElsewhere = 4,
}

/**
 * Response is the calendar owner's answer to an invitation: the PARTSTAT of
 * their ATTENDEE line, as Response in meeting.go.
 */
export enum Response {
  /** Unknown: no attendee lines, or the owner could not be identified. */
  Unknown = 0,
  Accepted = 1,
  Tentative = 2,
  NeedsAction = 3,
  Declined = 4,
}

/** Meeting is one (expanded) occurrence. Times are epoch milliseconds. */
export interface Meeting {
  uid: string;
  summary: string;
  start: number;
  end: number;
  location: string;
  join_url: string;
  organizer: string;
  show_as: ShowAs;
  /** response: the owner's answer to the invitation, when the feed says. */
  response: Response;
  all_day: boolean;
  free_busy: boolean;
  /** placeholder: only a placeholder title ("Busy") and times. */
  placeholder: boolean;
  /** occurrence tells occurrences of one recurring event apart ("" for singles). */
  occurrence: string;
}

/** key identifies one occurrence: UID plus start, as Meeting.Key in Go. */
export function meeting_key(m: Meeting): string {
  return `${m.uid}@${Math.floor(m.start / 1000)}`;
}

/** match_id survives a move: UID plus the occurrence's original start. */
export function match_id(m: Meeting): string {
  if (m.occurrence === "") {
    return m.uid;
  }
  return `${m.uid}|${m.occurrence}`;
}

export interface Feed {
  url: string;
  /** authorization: the full Authorization header value, or "". */
  authorization: string;
}

export interface Webhook {
  url: string;
  format: WebhookFormat;
}

export interface Settings {
  feeds: Feed[];
  webhooks: Webhook[];
  reminder_minutes: number[];
  timezone: string;
  skip_free: boolean;
  skip_all_day: boolean;
  late_window_minutes: number;
  fetch_interval_minutes: number;
  free_busy: FreeBusyMode;
  free_busy_include_away: boolean;
  free_busy_first_only: boolean;
  calendar_name: string;
  change_alerts: boolean;
  change_window_hours: number;
  change_alert_details: boolean;
  /** warnings: one line per setting that fell back to a default (never a URL or secret). */
  warnings: string[];
}

/** Env is the Worker's bindings: secrets, plain variables and KV. */
export interface Env {
  STATE: KVNamespace;
  CALENDAR_URL?: string;
  CALENDAR_AUTH?: string;
  WEBHOOK_URL?: string;
  WEBHOOK_FORMAT?: string;
  REMINDER_MINUTES?: string;
  TIMEZONE?: string;
  SKIP_FREE?: string;
  SKIP_ALL_DAY?: string;
  LATE_WINDOW_MINUTES?: string;
  FETCH_INTERVAL_MINUTES?: string;
  FREEBUSY?: string;
  FREEBUSY_INCLUDE_AWAY?: string;
  FREEBUSY_FIRST_ONLY?: string;
  CALENDAR_NAME?: string;
  CHANGE_ALERTS?: string;
  CHANGE_WINDOW_HOURS?: string;
  CHANGE_ALERT_DETAILS?: string;
}

function list(v: string | undefined): string[] {
  if (v === undefined) {
    return [];
  }
  return v.split(/\s+/).filter((s) => s !== "");
}

/**
 * feed_url turns a webcal:// or webcals:// link (what iCloud and Outlook
 * offer) into https://, as normalizeURL in the desktop app: Workers' fetch
 * only speaks http and https.
 */
export function feed_url(u: string): string {
  const m = /^webcals?:\/\//i.exec(u);
  if (m === null) {
    return u;
  }
  return `https://${u.slice(m[0].length)}`;
}

function flag(v: string | undefined, fallback: boolean): boolean {
  if (v === undefined || v.trim() === "") {
    return fallback;
  }
  return ["1", "true", "yes", "on"].includes(v.trim().toLowerCase());
}

/** max_change_window_hours caps CHANGE_WINDOW_HOURS: four weeks. */
export const max_change_window_hours = 4 * 7 * 24;

/** max_reminder_minutes is the earliest reminder allowed: four weeks. */
export const max_reminder_minutes = 4 * 7 * 24 * 60;

function int(v: string | undefined, fallback: number): number {
  if (v === undefined || v.trim() === "") {
    return fallback;
  }
  const n = Number.parseInt(v, 10);
  if (Number.isNaN(n)) {
    return fallback;
  }
  return n;
}

/**
 * authorization_header turns CALENDAR_AUTH into a header value: a value that
 * already names a scheme ("Bearer abc") is used as is, "user:password"
 * becomes Basic auth.
 */
export function authorization_header(v: string | undefined): string {
  const s = (v ?? "").trim();
  if (s === "") {
    return "";
  }
  if (/^(bearer|basic|token)\s/i.test(s)) {
    return s;
  }
  if (s.includes(":")) {
    return `Basic ${base64_utf8(s)}`;
  }
  return `Bearer ${s}`;
}

/**
 * base64_utf8 encodes s as UTF-8 and then base64, as RFC 7617 and the
 * desktop app's SetBasicAuth do. btoa alone throws on any character past
 * U+00FF (which stopped every run) and sends Latin-1 for the rest.
 */
function base64_utf8(s: string): string {
  let bin = "";
  for (const b of new TextEncoder().encode(s)) {
    bin += String.fromCharCode(b);
  }
  return btoa(bin);
}

function host_of(u: string): string {
  try {
    return new URL(u).host;
  } catch {
    return "";
  }
}

/** is_web_url: whether u parses as an http or https URL with a host. */
function is_web_url(u: string): boolean {
  try {
    const p = new URL(u);
    return (p.protocol === "https:" || p.protocol === "http:") && p.host !== "";
  } catch {
    return false;
  }
}

/**
 * url_warnings names, by number only, the entries of a URL list that are not
 * web addresses: each would fail on every run, while the status page said ok.
 */
function url_warnings(name: string, urls: string[], warnings: string[]): void {
  const bad: number[] = [];
  urls.forEach((u, i) => {
    if (!is_web_url(u)) {
      bad.push(i + 1);
    }
  });
  if (bad.length === 1) {
    warnings.push(`${name} entry ${bad[0]} is not an http(s) link; it fails on every run`);
  } else if (bad.length > 1) {
    warnings.push(`${name} entries ${bad.join(", ")} are not http(s) links; they fail on every run`);
  }
}

function numbered(n: number[]): string {
  if (n.length === 1) {
    return `calendar ${n[0]} gets none`;
  }
  return `calendars ${n.join(", ")} get none`;
}

/**
 * feeds_from reads CALENDAR_URL and CALENDAR_AUTH. CALENDAR_AUTH is one
 * credential, for the calendar that needs a login, so it goes only to
 * calendars on the first CALENDAR_URL's host: a second calendar elsewhere
 * (a public holiday feed, say) never receives it. Warnings name calendars
 * by number, never by URL.
 */
function feeds_from(env: Env, warnings: string[]): Feed[] {
  const auth = authorization_header(env.CALENDAR_AUTH);
  const urls = list(env.CALENDAR_URL).map(feed_url);
  url_warnings("CALENDAR_URL", urls, warnings);
  const login_host = host_of(urls[0] ?? "");
  const without: number[] = [];
  const feeds = urls.map((url, i) => {
    if (auth === "") {
      return { url, authorization: "" };
    }
    if (login_host === "" || host_of(url) !== login_host) {
      without.push(i + 1);
      return { url, authorization: "" };
    }
    if (url.toLowerCase().startsWith("http:")) {
      warnings.push(`calendar ${i + 1}: CALENDAR_AUTH is sent unencrypted over http://; use https://`);
    }
    return { url, authorization: auth };
  });
  if (without.length > 0) {
    warnings.push(`CALENDAR_AUTH goes only to calendars on the first CALENDAR_URL's host; ${numbered(without)}`);
  }
  return feeds;
}

/** shown quotes a bad value for a warning, shortened and on one line. */
function shown(v: string): string {
  const t = v.replace(/\s+/g, " ").trim();
  return JSON.stringify(t.length > 40 ? `${t.slice(0, 40)}...` : t);
}

/**
 * load_settings reads the bindings. Bad values fall back to defaults, and each
 * fallback adds a line to warnings naming the variable and the bad value. Only
 * variables that never hold a URL or secret are reported.
 */
export function load_settings(env: Env): Settings {
  const warnings: string[] = [];
  const feeds = feeds_from(env, warnings);
  let format = (env.WEBHOOK_FORMAT ?? "ntfy").trim().toLowerCase() as WebhookFormat;
  if (!["ntfy", "slack", "discord", "json"].includes(format)) {
    warnings.push(`WEBHOOK_FORMAT ${shown(env.WEBHOOK_FORMAT ?? "")} is not ntfy, slack, discord or json; using ntfy`);
    format = "ntfy";
  }
  const entries = (env.REMINDER_MINUTES ?? "5").split(",").map((s) => s.trim());
  let minutes: number[] = [];
  const dropped: string[] = [];
  for (const e of entries) {
    // At most four weeks ahead, as MaxReminderMinutes in validate.go: the
    // schedule is expanded as far ahead as the earliest reminder.
    const n = /^\d+$/.test(e) ? Number(e) : Number.NaN;
    if (Number.isInteger(n) && n <= max_reminder_minutes) {
      minutes.push(n);
    } else {
      dropped.push(e);
    }
  }
  if (dropped.length > 0) {
    warnings.push(`REMINDER_MINUTES entries ignored: ${dropped.map(shown).join(", ")}`);
  }
  if (minutes.length === 0) {
    warnings.push("REMINDER_MINUTES has no usable entry; using 5");
    minutes = [5];
  }
  let tz = (env.TIMEZONE ?? "UTC").trim();
  if (tz === "" || !is_valid_zone(tz)) {
    if (env.TIMEZONE !== undefined && tz !== "") {
      warnings.push(`TIMEZONE ${shown(tz)} is not a known time zone; using UTC`);
    }
    tz = "UTC";
  }
  let fb = (env.FREEBUSY ?? "auto").trim().toLowerCase() as FreeBusyMode;
  if (!["auto", "on", "off"].includes(fb)) {
    warnings.push(`FREEBUSY ${shown(env.FREEBUSY ?? "")} is not auto, on or off; using auto`);
    fb = "auto";
  }
  const hook_urls = list(env.WEBHOOK_URL);
  url_warnings("WEBHOOK_URL", hook_urls, warnings);
  return {
    feeds,
    webhooks: hook_urls.map((url) => ({ url, format })),
    reminder_minutes: minutes,
    timezone: tz,
    skip_free: flag(env.SKIP_FREE, true),
    skip_all_day: flag(env.SKIP_ALL_DAY, true),
    late_window_minutes: Math.max(1, int(env.LATE_WINDOW_MINUTES, 10)),
    fetch_interval_minutes: Math.max(1, int(env.FETCH_INTERVAL_MINUTES, 5)),
    free_busy: fb,
    free_busy_include_away: flag(env.FREEBUSY_INCLUDE_AWAY, false),
    free_busy_first_only: flag(env.FREEBUSY_FIRST_ONLY, false),
    calendar_name: (env.CALENDAR_NAME ?? "").trim(),
    change_alerts: flag(env.CHANGE_ALERTS, false),
    // At most four weeks: the schedule is expanded this far ahead on every
    // fetch, and a year would cost far more CPU than a Worker gets.
    change_window_hours: Math.min(max_change_window_hours, Math.max(1, int(env.CHANGE_WINDOW_HOURS, 24))),
    change_alert_details: flag(env.CHANGE_ALERT_DETAILS, false),
    warnings,
  };
}
