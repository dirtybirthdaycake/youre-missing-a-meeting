import ICAL from "ical.js";
import { type Meeting, Response, ShowAs } from "./settings";
import { type WallClock, is_valid_zone, to_instant } from "./time";
import { type Observance, parse_utc_offset, vtimezone_zone } from "./vtimezone";
import { windows_zones } from "./windows_zones";

const DAY = 24 * 60 * 60 * 1000;
/** max_iterations stops a runaway rule (e.g. FREQ=SECONDLY) eating the CPU budget. */
const max_iterations = 20_000;

/*
 * Recurrence work is bounded as well. ical.js's iterator loops until a rule
 * matches, and some rules never do (FREQ=DAILY;BYMONTH=2;BYMONTHDAY=30); it
 * also walks a day at a time through a large INTERVAL. One invitation with
 * such a rule would spin until Cloudflare stops the run, every minute, and
 * no reminder would go out. So the iterator pays for its work in steps: a
 * candidate it checks, a day it moves forward, a BYDAY value it reads, a day
 * it lays out for a year, and three for each occurrence it yields. A series
 * stops once its candidates are past the window or it has spent
 * max_rule_steps, keeping the occurrences found by then. A feed may spend
 * max_feed_steps and fails past it, falling back to the cached schedule,
 * rather than dropping series that would then read as cancelled. A step
 * costs half a microsecond to a few: a series stops within about half a
 * second, a feed within a few seconds. An old series of "last weekday of
 * the month" since 2000 spends about 110,000 steps; most spend under 1,000.
 */
const max_rule_steps = 250_000;
const max_feed_steps = 2_000_000;
/** max_rule_values: rules listing more BY values than this are read as single events. */
const max_rule_values = 128;

/** FeedTooComplex: the feed's recurring events need more than max_feed_steps. */
export class FeedTooComplex extends Error {
  constructor() {
    super("the feed's recurring events are too many or too costly to expand");
  }
}

/** StopSeries ends one series: its steps ran out, or it is past the window. */
class StopSeries extends Error {}

/** Budget is the work left for the series being expanded and for the feed. */
interface Budget {
  series: number;
  feed: number;
  /** last_year: candidates after this year cannot reach the window. */
  last_year: number;
}

/**
 * spending is the budget of the expansion running now. ical.js runs the
 * first steps inside the iterator's constructor, before a subclass's own
 * fields exist, so the budget cannot live on the iterator. Expansion is
 * synchronous: one variable is enough.
 */
let spending: Budget | null = null;

function spend(steps: number): void {
  const b = spending;
  if (b === null) {
    return;
  }
  // A step count past what the series has left ends the series, not the feed.
  const cost = Math.min(Number.isNaN(steps) ? 1 : Math.max(1, steps), b.series + 1);
  b.series -= cost;
  b.feed -= cost;
  if (b.feed < 0) {
    throw new FeedTooComplex();
  }
  if (b.series < 0) {
    throw new StopSeries();
  }
}

function stop_past_window(year: number): void {
  if (spending !== null && year > spending.last_year) {
    throw new StopSeries();
  }
}

function values_in(parts: Record<string, unknown[] | undefined>, name: string): number {
  return parts[name]?.length ?? 0;
}

/**
 * BoundedIterator is ical.js's iterator paying for its work. Every loop in
 * ical.js's recurrence code checks candidates, moves forward by days, reads
 * BYDAY values or lays out a year; each of those is charged here.
 */
class BoundedIterator extends ICAL.RecurIterator {
  override check_contracting_rules(): boolean {
    spend(1);
    stop_past_window(this.last.year);
    return super.check_contracting_rules();
  }

  override increment_monthday(inc: number): void {
    spend(inc);
    super.increment_monthday(inc);
  }

  override ruleDayOfWeek(dow: string, week_start?: Parameters<ICAL.RecurIterator["ruleDayOfWeek"]>[1]): [number, number] {
    spend(1);
    return super.ruleDayOfWeek(dow, week_start) as [number, number];
  }

  override expand_by_day(year: number): number[] {
    const days = super.expand_by_day(year);
    spend(days.length);
    return days;
  }

  override expand_year_days(year: number): number {
    stop_past_window(year);
    // Month and day pairs, and two week numbers a month with BYWEEKNO.
    const parts = this.rule.parts as Record<string, unknown[] | undefined>;
    const months = values_in(parts, "BYMONTH");
    spend(1 + months * values_in(parts, "BYMONTHDAY") + (values_in(parts, "BYWEEKNO") > 0 ? 12 * months : 0));
    return super.expand_year_days(year);
  }
}

/** rule_values counts the values in a rule's BY parts. */
function rule_values(rule: ICAL.Recur): number {
  let n = 0;
  for (const values of Object.values(rule.parts as Record<string, unknown[] | undefined>)) {
    n += values?.length ?? 0;
  }
  return n;
}

/** The titles free/busy feeds put on every block, as in freebusy.go. */
const placeholder_summaries = new Set([
  "",
  "busy",
  "free",
  "tentative",
  "away",
  "oof",
  "out of office",
  "working elsewhere",
]);

const conference_hosts = [
  "teams.microsoft.com",
  "meet.google.com",
  "zoom.us",
  "webex.com",
  "gotomeeting.com",
  "bluejeans.com",
  "whereby.com",
];

interface DateValue {
  wall: WallClock;
  /** zone: an IANA name, "UTC", or "" for floating (the user's zone). */
  zone: string;
  all_day: boolean;
}

interface RawEvent {
  uid: string;
  summary: string;
  start: DateValue;
  duration_ms: number;
  location: string;
  join_url: string;
  organizer: string;
  description: string;
  cancelled: boolean;
  show_as: ShowAs;
  response: Response;
  sequence: number;
  rrule: ICAL.Recur | null;
  exdates: DateValue[];
  recurrence_id: DateValue | null;
}

/** Prop is one content line: NAME;PARAM=x:value. */
interface Prop {
  params: Record<string, string>;
  value: string;
}

/** VEvent maps an upper-case property name to its lines. */
type VEvent = Map<string, Prop[]>;

function unescape_text(v: string): string {
  return v.replace(/\\([\\;,nN])/g, (_m, c: string) => {
    if (c === "n" || c === "N") {
      return "\n";
    }
    return c;
  });
}

function parse_line(line: string): { name: string; prop: Prop } | null {
  // The value starts at the first colon outside a quoted parameter.
  let quoted = false;
  let colon = -1;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (ch === '"') {
      quoted = !quoted;
    } else if (ch === ":" && !quoted) {
      colon = i;
      break;
    }
  }
  if (colon < 0) {
    return null;
  }
  const head = line.slice(0, colon).split(";");
  const params: Record<string, string> = {};
  for (const p of head.slice(1)) {
    const eq = p.indexOf("=");
    if (eq > 0) {
      params[p.slice(0, eq).toUpperCase()] = p.slice(eq + 1);
    }
  }
  return { name: (head[0] ?? "").toUpperCase(), prop: { params, value: line.slice(colon + 1) } };
}

/** Document is a feed's VEVENTs and its owner's address ("" if unnamed). */
interface Document {
  events: VEvent[];
  owner: string;
  /** zones maps each VTIMEZONE's TZID to a zone string (see vtimezone.ts). */
  zones: Map<string, string>;
}

/** Feed zones maps a TZID defined by the feed to a zone string. */
type FeedZones = Map<string, string>;

/** ZoneBuilder collects one VTIMEZONE while its lines go by. */
class ZoneBuilder {
  tzid = "";
  standard: Observance[] = [];
  daylight: Observance[] = [];
  private kind: "standard" | "daylight" | null = null;
  private dtstart = "";
  private offset: number | null = null;
  private rrule = "";

  begin(kind: "standard" | "daylight"): void {
    this.kind = kind;
    this.dtstart = "";
    this.offset = null;
    this.rrule = "";
  }

  end(): void {
    if (this.kind !== null && this.offset !== null && /^\d{8}T\d{6}$/.test(this.dtstart)) {
      this[this.kind].push({ dtstart: this.dtstart, offset: this.offset, rrule: this.rrule });
    }
    this.kind = null;
  }

  line(name: string, value: string): void {
    if (this.kind === null) {
      if (name === "TZID") {
        this.tzid = value.trim().replace(/^["']|["']$/g, "");
      }
      return;
    }
    if (name === "DTSTART") {
      this.dtstart = value.trim();
    } else if (name === "TZOFFSETTO") {
      this.offset = parse_utc_offset(value);
    } else if (name === "RRULE") {
      this.rrule = value.trim();
    }
  }
}

/**
 * read_vevents returns the VEVENTs of a document. It is a plain line reader
 * (unfold, split) rather than a full jCal parse, which costs too much CPU for
 * a free-tier Worker on a large feed; ical.js still does RRULE and DURATION.
 */
function read_vevents(ics: string): Document {
  if (!/^\s*BEGIN:VCALENDAR/i.test(ics)) {
    throw new Error("not an iCalendar document");
  }
  const lines = ics.replace(/\r?\n[ \t]/g, "").split(/\r?\n/);
  const out: VEvent[] = [];
  let owner = "";
  let current: VEvent | null = null;
  let depth = 0;
  const zones: FeedZones = new Map();
  let zone: ZoneBuilder | null = null;
  // outer counts the components open outside a VEVENT: 1 is VCALENDAR itself.
  let outer = 0;
  for (const line of lines) {
    const upper = line.toUpperCase();
    if (upper === "BEGIN:VEVENT") {
      current = new Map();
      depth = 0;
      continue;
    }
    if (current === null) {
      if (upper === "BEGIN:VTIMEZONE") {
        zone = new ZoneBuilder();
      } else if (zone !== null && upper === "END:VTIMEZONE") {
        const key = vtimezone_zone(zone.standard, zone.daylight);
        if (zone.tzid !== "" && key !== null) {
          zones.set(zone.tzid, key);
        }
        zone = null;
      } else if (zone !== null) {
        if (upper === "BEGIN:STANDARD" || upper === "BEGIN:DAYLIGHT") {
          zone.begin(upper === "BEGIN:STANDARD" ? "standard" : "daylight");
        } else if (upper === "END:STANDARD" || upper === "END:DAYLIGHT") {
          zone.end();
        } else {
          const parsed = parse_line(line);
          if (parsed !== null) {
            zone.line(parsed.name, parsed.prop.value);
          }
          continue;
        }
      }
      if (upper.startsWith("BEGIN:")) {
        outer++;
      } else if (upper.startsWith("END:")) {
        outer--;
      } else if (outer === 1 && owner === "" && upper.startsWith("X-WR-CALNAME")) {
        owner = calendar_owner(parse_line(line));
      }
      continue;
    }
    if (upper === "END:VEVENT") {
      out.push(current);
      current = null;
      continue;
    }
    // Skip nested components such as VALARM.
    if (upper.startsWith("BEGIN:")) {
      depth++;
      continue;
    }
    if (upper.startsWith("END:")) {
      depth--;
      continue;
    }
    if (depth > 0) {
      continue;
    }
    const parsed = parse_line(line);
    if (parsed === null) {
      continue;
    }
    const list = current.get(parsed.name) ?? [];
    list.push(parsed.prop);
    current.set(parsed.name, list);
  }
  return { events: out, owner, zones };
}

/** mail_address strips "mailto:" from an ORGANIZER or ATTENDEE value. */
export function mail_address(v: string): string {
  return v.trim().replace(/^mailto:/i, "").trim().toLowerCase();
}

function is_address(s: string): boolean {
  const at = s.indexOf("@");
  return at > 0 && at < s.length - 1 && !/[ \t]/.test(s);
}

/**
 * calendar_owner is the owner's address, in lower case, when the feed names
 * it: Google titles a person's calendar (X-WR-CALNAME) with their address.
 * "" when it does not.
 */
function calendar_owner(line: { name: string; prop: Prop } | null): string {
  if (line === null || line.name !== "X-WR-CALNAME") {
    return "";
  }
  const name = unescape_text(line.prop.value).trim().toLowerCase();
  return is_address(name) ? name : "";
}

/** parse_partstat reads a PARTSTAT parameter, as parse_partstat in parse.go. */
export function parse_partstat(v: string): Response {
  switch (v.replace(/^"|"$/g, "").trim().toUpperCase()) {
    case "ACCEPTED":
      return Response.Accepted;
    case "TENTATIVE":
      return Response.Tentative;
    case "NEEDS-ACTION":
      return Response.NeedsAction;
    case "DECLINED":
      return Response.Declined;
    default:
      return Response.Unknown;
  }
}

/**
 * owner_response finds the owner's ATTENDEE line and reads its PARTSTAT.
 * The organizer of a meeting has accepted it.
 */
function owner_response(c: VEvent, owner: string): Response {
  if (owner === "") {
    return Response.Unknown;
  }
  const organizer = first(c, "ORGANIZER");
  if (organizer !== undefined && mail_address(organizer.value) === owner) {
    return Response.Accepted;
  }
  for (const p of c.get("ATTENDEE") ?? []) {
    if (mail_address(p.value) !== owner) {
      continue;
    }
    const partstat = p.params.PARTSTAT;
    if (partstat === undefined) {
      return Response.NeedsAction; // RFC 5545's default
    }
    return parse_partstat(partstat);
  }
  return Response.Unknown;
}

export interface ParseOptions {
  /** timezone is the user's zone: floating and all-day times use it. */
  timezone: string;
  /** from and until bound recurrence expansion (epoch ms). */
  from: number;
  until: number;
}

/**
 * resolve_zone maps a TZID to a zone: Windows names, IANA names, then a
 * VTIMEZONE the feed defines itself (zones), else the fallback.
 */
export function resolve_zone(tzid: string, fallback: string, zones?: FeedZones): string {
  const name = tzid.replace(/^["']|["']$/g, "").trim();
  if (name === "") {
    return fallback;
  }
  const win = windows_zones[name];
  if (win !== undefined) {
    return win;
  }
  if (is_valid_zone(name)) {
    return name;
  }
  return zones?.get(name) ?? fallback;
}

function read_date(prop: Prop | undefined, tz: string, zones: FeedZones, raw_value?: string): DateValue | null {
  if (prop === undefined) {
    return null;
  }
  const raw = (raw_value ?? prop.value).trim();
  const m = /^(\d{4})(\d{2})(\d{2})(?:T(\d{2})(\d{2})(\d{2})(Z)?)?$/.exec(raw);
  if (m === null) {
    return null;
  }
  const wall: WallClock = {
    year: Number(m[1]),
    month: Number(m[2]),
    day: Number(m[3]),
    hour: Number(m[4] ?? 0),
    minute: Number(m[5] ?? 0),
    second: Number(m[6] ?? 0),
  };
  if (m[4] === undefined) {
    // An all-day event starts at the user's local midnight.
    return { wall, zone: tz, all_day: true };
  }
  if (m[7] === "Z") {
    return { wall, zone: "UTC", all_day: false };
  }
  let zone = tz;
  const tzid = prop.params.TZID;
  if (tzid !== undefined) {
    zone = resolve_zone(tzid, tz, zones);
  }
  return { wall, zone, all_day: false };
}

function instant(d: DateValue): number {
  return to_instant(d.wall, d.zone);
}

function first(c: VEvent, name: string): Prop | undefined {
  return c.get(name)?.[0];
}

/**
 * max_text_chars bounds a meeting's title and location, as max_text_runes in
 * parse.go: anyone who can send an invitation chooses them, and chat
 * services refuse long messages (Discord's limit is 2,000 characters), which
 * would fail every reminder for the meeting.
 */
export const max_text_chars = 1024;

/** clip_text cuts s to max_text_chars code points, ending in "…" when cut. */
export function clip_text(s: string): string {
  if (s.length <= max_text_chars) {
    return s; // no more UTF-16 units than the limit, so no more code points
  }
  const chars = Array.from(s);
  if (chars.length <= max_text_chars) {
    return s;
  }
  return `${chars.slice(0, max_text_chars - 1).join("")}…`;
}

function text(c: VEvent, name: string): string {
  const p = first(c, name);
  if (p === undefined) {
    return "";
  }
  return unescape_text(p.value);
}

function trim_url_word(word: string): string {
  return word.replace(/^[<>()[\]"',;]+|[<>()[\]"',;]+$/g, "");
}

/**
 * max_url_chars is the longest link taken as a join link, as max_url_bytes
 * in parse.go: a longer one would push every reminder past chat services'
 * message limits, and cutting it would break it.
 */
export const max_url_chars = 1024;

function http_url(word: string): URL | null {
  // Most words are not links; new URL throwing on each one is costly.
  if (word.length > max_url_chars || !/^https?:\/\//i.test(word)) {
    return null;
  }
  try {
    const u = new URL(word);
    if (u.protocol === "http:" || u.protocol === "https:") {
      return u;
    }
  } catch {
    // not a URL
  }
  return null;
}

/** extract_url finds the first http(s) URL in free text. */
export function extract_url(s: string): string {
  for (const raw of s.split(/\s+/)) {
    const word = trim_url_word(raw);
    if (http_url(word) !== null) {
      return word;
    }
  }
  return "";
}

/** extract_conference_url prefers known video-conferencing links. */
export function extract_conference_url(s: string): string {
  for (const raw of s.split(/\s+/)) {
    const word = trim_url_word(raw);
    const u = http_url(word);
    if (u === null) {
      continue;
    }
    for (const host of conference_hosts) {
      if (u.hostname === host || u.hostname.endsWith(`.${host}`)) {
        return word;
      }
    }
  }
  return extract_url(s);
}

/**
 * show_as reads X-MICROSOFT-CDO-BUSYSTATUS, which is more precise than TRANSP
 * and so wins over it (as parseShowAs in parse.go): Outlook can publish an
 * invitation not yet accepted as TRANSPARENT and TENTATIVE, and it must not
 * be taken for free.
 */
function show_as(c: VEvent): ShowAs {
  switch (text(c, "X-MICROSOFT-CDO-BUSYSTATUS").toUpperCase()) {
    case "FREE":
      return ShowAs.Free;
    case "TENTATIVE":
      return ShowAs.Tentative;
    case "OOF":
      return ShowAs.OOF;
    case "WORKINGELSEWHERE":
      return ShowAs.WorkingElsewhere;
    case "BUSY":
      return ShowAs.Busy;
  }
  if (text(c, "TRANSP").toUpperCase() === "TRANSPARENT") {
    return ShowAs.Free;
  }
  return ShowAs.Busy;
}

/** outside: a single event (or a lone override) that cannot touch the window. */
function outside(start: number, end: number, opts: ParseOptions): boolean {
  return end < opts.from - DAY || start > opts.until + DAY;
}

function read_event(c: VEvent, opts: ParseOptions, owner: string, zones: FeedZones): RawEvent | null {
  const tz = opts.timezone;
  const start = read_date(first(c, "DTSTART"), tz, zones);
  if (start === null) {
    return null;
  }
  const start_ms = instant(start);
  let duration_ms = 0;
  const end = read_date(first(c, "DTEND"), tz, zones);
  const dur = first(c, "DURATION");
  if (end !== null) {
    duration_ms = instant(end) - start_ms;
  } else if (dur !== undefined) {
    duration_ms = ICAL.Duration.fromString(dur.value.trim()).toSeconds() * 1000;
  }
  // Most of a large feed is history: skip it before the costly parts.
  const recurrence_id = read_date(first(c, "RECURRENCE-ID"), tz, zones);
  if (!c.has("RRULE") && outside(start_ms, start_ms + duration_ms, opts)) {
    if (recurrence_id === null) {
      return null;
    }
    const original = instant(recurrence_id);
    if (outside(original, original + duration_ms, opts)) {
      return null;
    }
  }
  const summary = text(c, "SUMMARY");
  let uid = text(c, "UID");
  if (uid === "") {
    uid = `noid-${summary || "unknown"}`;
  }
  const location = text(c, "LOCATION");
  const description = text(c, "DESCRIPTION");
  let join_url = extract_url(location);
  if (join_url === "") {
    // Only an http(s) link, as in parse.go: it goes into webhook messages.
    join_url = extract_url(text(c, "URL"));
  }
  if (join_url === "") {
    join_url = extract_conference_url(description);
  }
  const exdates: DateValue[] = [];
  for (const p of c.get("EXDATE") ?? []) {
    for (const v of p.value.split(",")) {
      const d = read_date(p, tz, zones, v);
      if (d !== null) {
        exdates.push(d);
      }
    }
  }
  let rrule: ICAL.Recur | null = null;
  const rule = first(c, "RRULE");
  if (rule !== undefined) {
    try {
      rrule = ICAL.Recur.fromString(rule.value.trim());
    } catch {
      rrule = null; // an unreadable rule: treat the event as a single one
    }
  }
  return {
    uid,
    summary: clip_text(summary),
    start,
    duration_ms: Math.max(0, duration_ms),
    location: clip_text(location),
    join_url,
    organizer: clip_text(text(c, "ORGANIZER").replace(/^mailto:/i, "")),
    description,
    cancelled: text(c, "STATUS").toUpperCase() === "CANCELLED",
    show_as: show_as(c),
    response: owner_response(c, owner),
    sequence: Number.parseInt(text(c, "SEQUENCE") || "0", 10) || 0,
    rrule,
    exdates,
    recurrence_id,
  };
}

function is_placeholder(e: RawEvent): boolean {
  if (!placeholder_summaries.has(e.summary.trim().toLowerCase())) {
    return false;
  }
  return e.location === "" && e.join_url === "" && e.organizer === "" && e.description.trim() === "";
}

function occurrence_id(original: number): string {
  return new Date(original).toISOString().replace(/[-:]/g, "").replace(/\.\d{3}/, "");
}

function to_meeting(e: RawEvent, start: number, original: number | null): Meeting {
  let occurrence = "";
  if (original !== null) {
    occurrence = occurrence_id(original);
  }
  return {
    uid: e.uid,
    summary: e.summary,
    start,
    end: start + e.duration_ms,
    location: e.location,
    join_url: e.join_url,
    organizer: e.organizer,
    show_as: e.show_as,
    response: e.response,
    all_day: e.start.all_day,
    free_busy: false,
    placeholder: is_placeholder(e),
    occurrence,
  };
}

const day_codes = ["SU", "MO", "TU", "WE", "TH", "FR", "SA"];

/**
 * fast_forward moves the start of an open-ended DAILY or WEEKLY rule forward
 * by whole periods to just before the window, so a years-old series is not
 * stepped through one occurrence at a time. Shifting by whole periods keeps
 * every occurrence on the same grid. Rules with COUNT, or with BY parts other
 * than BYDAY, are left alone. skip_first is set when the moved start would be
 * emitted although it is not on a BYDAY day (RFC 5545 always emits DTSTART).
 */
export function fast_forward(rule: ICAL.Recur, w: WallClock, from: number): { wall: WallClock; skip_first: boolean } {
  const unchanged = { wall: w, skip_first: false };
  let period_days = 0;
  if (rule.freq === "DAILY") {
    period_days = rule.interval;
  } else if (rule.freq === "WEEKLY") {
    period_days = 7 * rule.interval;
  }
  if (period_days <= 0 || rule.count) {
    return unchanged;
  }
  const all_parts = rule.parts as Record<string, unknown[] | undefined>;
  const parts = Object.keys(all_parts).filter((k) => (all_parts[k] ?? []).length > 0);
  if (parts.some((k) => k !== "BYDAY")) {
    return unchanged;
  }
  const period = period_days * DAY;
  const naive = Date.UTC(w.year, w.month - 1, w.day, w.hour, w.minute, w.second);
  const target = from - 2 * DAY - period;
  if (naive >= target) {
    return unchanged;
  }
  const d = new Date(naive + Math.floor((target - naive) / period) * period);
  const byday = rule.parts.BYDAY ?? [];
  const on_grid = byday.length === 0 || byday.some((code) => code.endsWith(day_codes[d.getUTCDay()] as string));
  return {
    wall: {
      year: d.getUTCFullYear(),
      month: d.getUTCMonth() + 1,
      day: d.getUTCDate(),
      hour: d.getUTCHours(),
      minute: d.getUTCMinutes(),
      second: d.getUTCSeconds(),
    },
    skip_first: !on_grid,
  };
}

/**
 * expand yields the start instants of a recurring master inside [from,
 * until], spending from budget. A rule ical.js refuses (BYYEARDAY in a
 * MONTHLY rule, say) reads as a single event, as an unreadable one does.
 */
function expand(master: RawEvent, from: number, until: number, budget: Budget): number[] {
  const rule = master.rrule as ICAL.Recur;
  const excluded = new Set(master.exdates.map((d) => Math.floor(instant(d) / 1000)));
  const keep = (t: number) => t + master.duration_ms >= from && !excluded.has(Math.floor(t / 1000));
  const single = () => {
    const t = instant(master.start);
    if (t <= until && keep(t)) {
      return [t];
    }
    return [];
  };
  if (rule_values(rule) > max_rule_values) {
    return single();
  }
  const { wall: w, skip_first } = fast_forward(rule, master.start.wall, from);
  const dtstart = new ICAL.Time({
    year: w.year,
    month: w.month,
    day: w.day,
    hour: w.hour,
    minute: w.minute,
    second: w.second,
    isDate: master.start.all_day,
  }, ICAL.Timezone.localTimezone);
  const out: number[] = [];
  budget.series = max_rule_steps;
  budget.last_year = new Date(until + 2 * DAY).getUTCFullYear();
  spending = budget;
  try {
    const it = new BoundedIterator({ rule, dtstart });
    if (skip_first) {
      it.next();
    }
    for (let i = 0; i < max_iterations; i++) {
      const next = it.next();
      if (!next) {
        break;
      }
      spend(3);
      const wall = { year: next.year, month: next.month, day: next.day, hour: next.hour, minute: next.minute, second: next.second };
      // Zone offsets stay within a day, so skip far-past occurrences without
      // the (comparatively costly) zone conversion.
      if (Date.UTC(wall.year, wall.month - 1, wall.day, wall.hour, wall.minute, wall.second) + master.duration_ms < from - DAY) {
        continue;
      }
      const t = to_instant(wall, master.start.zone);
      if (t > until) {
        break;
      }
      if (keep(t)) {
        out.push(t);
      }
    }
  } catch (e) {
    if (e instanceof FeedTooComplex) {
      throw e;
    }
    if (!(e instanceof StopSeries) && out.length === 0) {
      return single();
    }
  } finally {
    spending = null;
  }
  return out;
}

/**
 * parse_feed turns an iCalendar document into the meetings that overlap
 * [from, until], with recurrences expanded in each event's own zone (so DST
 * is right), overrides applied, and cancelled occurrences dropped.
 */
export function parse_feed(ics: string, opts: ParseOptions): Meeting[] {
  const masters = new Map<string, RawEvent>();
  const overrides = new Map<string, RawEvent[]>();
  const singles: RawEvent[] = [];
  const doc = read_vevents(ics);
  for (const c of doc.events) {
    const e = read_event(c, opts, doc.owner, doc.zones);
    if (e === null) {
      continue;
    }
    if (e.recurrence_id !== null) {
      const list = overrides.get(e.uid) ?? [];
      list.push(e);
      overrides.set(e.uid, list);
    } else if (e.rrule !== null) {
      masters.set(e.uid, e);
    } else {
      singles.push(e);
    }
  }

  const candidates: { e: RawEvent; m: Meeting }[] = [];
  for (const e of singles) {
    candidates.push({ e, m: to_meeting(e, instant(e.start), null) });
  }
  const budget: Budget = { series: 0, feed: max_feed_steps, last_year: 0 };
  for (const master of masters.values()) {
    const ovs = overrides.get(master.uid) ?? [];
    for (const t of expand(master, opts.from - DAY, opts.until, budget)) {
      const ov = ovs.find((o) => Math.abs(instant(o.recurrence_id as DateValue) - t) < 1000);
      if (ov !== undefined) {
        candidates.push({ e: ov, m: to_meeting(ov, instant(ov.start), t) });
      } else {
        candidates.push({ e: master, m: to_meeting(master, t, t) });
      }
    }
  }
  // Overrides whose master is not in the feed.
  for (const [uid, ovs] of overrides) {
    if (masters.has(uid)) {
      continue;
    }
    for (const ov of ovs) {
      const original = instant(ov.recurrence_id as DateValue);
      candidates.push({ e: ov, m: to_meeting(ov, instant(ov.start), original) });
    }
  }

  // Deduplicate by UID + start, keeping the highest SEQUENCE.
  const best = new Map<string, { e: RawEvent; m: Meeting }>();
  for (const c of candidates) {
    const k = `${c.m.uid}@${Math.floor(c.m.start / 1000)}`;
    const prev = best.get(k);
    if (prev === undefined || c.e.sequence > prev.e.sequence) {
      best.set(k, c);
    }
  }
  const out: Meeting[] = [];
  for (const c of best.values()) {
    if (c.e.cancelled) {
      continue;
    }
    if (c.m.end < opts.from || c.m.start > opts.until) {
      continue;
    }
    out.push(c.m);
  }
  out.sort((a, b) => a.start - b.start);
  return out;
}
