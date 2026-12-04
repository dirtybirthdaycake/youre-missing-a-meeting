// Time zone arithmetic with Intl only (Workers have no tz database files).

import { is_vtz_zone, vtz_offset } from "./vtimezone";

const MINUTE = 60_000;

export interface WallClock {
  year: number;
  month: number; // 1-12
  day: number;
  hour: number;
  minute: number;
  second: number;
}

const formatters = new Map<string, Intl.DateTimeFormat>();

function parts_formatter(tz: string): Intl.DateTimeFormat {
  let f = formatters.get(tz);
  if (f === undefined) {
    f = new Intl.DateTimeFormat("en-US", {
      timeZone: tz,
      hourCycle: "h23",
      year: "numeric",
      month: "numeric",
      day: "numeric",
      hour: "numeric",
      minute: "numeric",
      second: "numeric",
      weekday: "short",
    });
    formatters.set(tz, f);
  }
  return f;
}

/** is_valid_zone reports whether Intl knows the IANA zone name. */
export function is_valid_zone(tz: string): boolean {
  try {
    parts_formatter(tz);
    return true;
  } catch {
    return false;
  }
}

/** wall_clock is the local date and time of instant t in zone tz. */
export function wall_clock(t: number, tz: string): WallClock & { weekday: number } {
  const out = { year: 0, month: 0, day: 0, hour: 0, minute: 0, second: 0, weekday: 0 };
  for (const p of parts_formatter(tz).formatToParts(new Date(t))) {
    switch (p.type) {
      case "year":
        out.year = Number(p.value);
        break;
      case "month":
        out.month = Number(p.value);
        break;
      case "day":
        out.day = Number(p.value);
        break;
      case "hour":
        out.hour = Number(p.value);
        break;
      case "minute":
        out.minute = Number(p.value);
        break;
      case "second":
        out.second = Number(p.value);
        break;
      case "weekday":
        out.weekday = WEEKDAYS.indexOf(p.value);
        break;
    }
  }
  return out;
}

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

const QUARTER_HOUR = 15 * MINUTE;
const offsets = new Map<string, number>();

/**
 * offset_at is the zone's UTC offset at t. Zone transitions fall on quarter
 * hours, so offsets are cached per quarter hour: a large feed converts
 * thousands of times and Intl is the expensive part.
 */
function offset_at(t: number, tz: string): number {
  if (tz === "UTC") {
    return 0;
  }
  if (is_vtz_zone(tz)) {
    return vtz_offset(t, tz);
  }
  const bucket = Math.floor(t / QUARTER_HOUR) * QUARTER_HOUR;
  const key = `${tz}|${bucket}`;
  const hit = offsets.get(key);
  if (hit !== undefined) {
    return hit;
  }
  const w = wall_clock(bucket, tz);
  const off = Date.UTC(w.year, w.month - 1, w.day, w.hour, w.minute, w.second) - bucket;
  if (offsets.size > 50_000) {
    offsets.clear();
  }
  offsets.set(key, off);
  return off;
}

/**
 * to_instant turns a wall-clock time in zone tz into milliseconds since the
 * epoch. A time skipped by a DST jump lands after the jump.
 */
export function to_instant(w: WallClock, tz: string): number {
  const guess = Date.UTC(w.year, w.month - 1, w.day, w.hour, w.minute, w.second);
  const o1 = offset_at(guess, tz);
  const t1 = guess - o1;
  const o2 = offset_at(t1, tz);
  if (o1 === o2) {
    return t1;
  }
  const t2 = guess - o2;
  if (offset_at(t2, tz) === o2) {
    return t2;
  }
  return Math.max(t1, t2);
}

/** clock is "3:04 PM" in zone tz, like Go's "3:04 PM" layout. */
export function clock(t: number, tz: string): string {
  const w = wall_clock(t, tz);
  let h = w.hour % 12;
  if (h === 0) {
    h = 12;
  }
  let suffix = "AM";
  if (w.hour >= 12) {
    suffix = "PM";
  }
  return `${h}:${String(w.minute).padStart(2, "0")} ${suffix}`;
}

/** clock_range is "10:00 AM–10:30 AM". */
export function clock_range(start: number, end: number, tz: string): string {
  return `${clock(start, tz)}–${clock(end, tz)}`;
}

function same_day(a: number, b: number, tz: string): boolean {
  const x = wall_clock(a, tz);
  const y = wall_clock(b, tz);
  return x.year === y.year && x.month === y.month && x.day === y.day;
}

/** day_word is "today", "tomorrow" or "Mon Jan 2", relative to now. */
export function day_word(t: number, now: number, tz: string): string {
  if (same_day(t, now, tz)) {
    return "today";
  }
  // Noon today plus a day is always tomorrow, whatever DST does.
  const n = wall_clock(now, tz);
  const tomorrow = to_instant({ ...n, hour: 12, minute: 0, second: 0 }, tz) + 24 * 60 * MINUTE;
  if (same_day(t, tomorrow, tz)) {
    return "tomorrow";
  }
  const w = wall_clock(t, tz);
  return `${WEEKDAYS[w.weekday]} ${MONTHS[w.month - 1]} ${w.day}`;
}

export { same_day };

/** rfc3339 formats t in zone tz with its offset, like Go's time.RFC3339. */
export function rfc3339(t: number, tz: string): string {
  const w = wall_clock(t, tz);
  const off = Math.round(offset_at(t, tz) / MINUTE);
  const pad = (n: number) => String(n).padStart(2, "0");
  const base = `${w.year}-${pad(w.month)}-${pad(w.day)}T${pad(w.hour)}:${pad(w.minute)}:${pad(w.second)}`;
  if (off === 0) {
    return `${base}Z`;
  }
  let sign = "+";
  if (off < 0) {
    sign = "-";
  }
  const a = Math.abs(off);
  return `${base}${sign}${pad(Math.floor(a / 60))}:${pad(a % 60)}`;
}

/** minutes_until rounds to the nearest minute, as the desktop app does. */
export function minutes_until(start: number, now: number): number {
  return Math.floor((start - now + 30_000) / MINUTE);
}

/** length_text is "30 min", "1 h" or "1 h 30 min". */
export function length_text(ms: number): string {
  const mins = Math.trunc(ms / MINUTE);
  if (mins < 60) {
    return `${mins} min`;
  }
  if (mins % 60 === 0) {
    return `${mins / 60} h`;
  }
  return `${Math.floor(mins / 60)} h ${mins % 60} min`;
}
