// Time zones defined by a feed's own VTIMEZONE blocks, as
// desktop/internal/calendar/vtimezone.go: only the latest STANDARD and
// DAYLIGHT observances count. When both repeat yearly on an "nth weekday of
// the month" rule the zone follows that rule in every year, otherwise it is a
// fixed offset (the latest standard one).
//
// A zone is carried around as a plain string, "vtz:" plus its own definition,
// so it can stand in anywhere an IANA name does (see offset_at in time.ts).

export const VTZ_PREFIX = "vtz:";

/** Observance is one STANDARD or DAYLIGHT block of a VTIMEZONE. */
export interface Observance {
  /** dtstart: "YYYYMMDDTHHMMSS" as written (a local wall time). */
  dtstart: string;
  /** offset: TZOFFSETTO in seconds east of UTC. */
  offset: number;
  rrule: string;
}

/** parse_utc_offset reads +HHMM or +HHMMSS into seconds east of UTC. */
export function parse_utc_offset(v: string): number | null {
  const m = /^([+-])(\d{2})(\d{2})(\d{2})?$/.exec(v.trim());
  if (m === null) {
    return null;
  }
  const secs = Number(m[2]) * 3600 + Number(m[3]) * 60 + Number(m[4] ?? 0);
  return m[1] === "-" ? -secs : secs;
}

const weekdays: Record<string, number> = { SU: 0, MO: 1, TU: 2, WE: 3, TH: 4, FR: 5, SA: 6 };

/** A Rule is "month.week.weekday.seconds-into-day" (week 5 is the last). */
function posix_rule(o: Observance): string | null {
  if (o.rrule === "") {
    return null;
  }
  const parts: Record<string, string> = {};
  for (const kv of o.rrule.split(";")) {
    const eq = kv.indexOf("=");
    if (eq >= 0) {
      parts[kv.slice(0, eq).trim().toUpperCase()] = kv.slice(eq + 1).trim().toUpperCase();
    }
  }
  if (parts.FREQ !== "YEARLY" || parts.UNTIL !== undefined || parts.COUNT !== undefined) {
    return null;
  }
  if (parts.INTERVAL !== undefined && parts.INTERVAL !== "" && parts.INTERVAL !== "1") {
    return null;
  }
  const month = Number(parts.BYMONTH);
  if (!Number.isInteger(month) || month < 1 || month > 12) {
    return null;
  }
  const byday = parts.BYDAY ?? "";
  if (byday.length < 2) {
    return null;
  }
  const day = weekdays[byday.slice(-2)];
  if (day === undefined) {
    return null;
  }
  const ord = byday.slice(0, -2);
  let week = 0;
  if (ord !== "") {
    const n = Number(ord.replace(/^\+/, ""));
    if (!Number.isInteger(n)) {
      return null;
    }
    if (n >= 1 && n <= 4) {
      week = n;
    } else if (n === 5 || n === -1) {
      week = 5;
    } else {
      return null;
    }
  } else {
    // "BYMONTHDAY=8,9,10,11,12,13,14;BYDAY=SU" is the second Sunday.
    const days = (parts.BYMONTHDAY ?? "").split(",");
    if (days.length !== 7) {
      return null;
    }
    const first = Number(days[0]);
    if (![1, 8, 15, 22].includes(first)) {
      return null;
    }
    week = (first - 1) / 7 + 1;
  }
  const h = Number(o.dtstart.slice(9, 11));
  const mi = Number(o.dtstart.slice(11, 13));
  const s = Number(o.dtstart.slice(13, 15));
  return `${month}.${week}.${day}.${h * 3600 + mi * 60 + s}`;
}

/**
 * vtimezone_zone turns the observances of one VTIMEZONE into a zone string,
 * or null when it has none that can be read.
 */
export function vtimezone_zone(standard: Observance[], daylight: Observance[]): string | null {
  const latest = (list: Observance[]): Observance | null => {
    let best: Observance | null = null;
    for (const o of list) {
      if (best === null || o.dtstart > best.dtstart) {
        best = o;
      }
    }
    return best;
  };
  const std = latest(standard);
  const dst = latest(daylight);
  if (std === null) {
    // A zone given only as DAYLIGHT is still a fixed offset.
    return dst === null ? null : `${VTZ_PREFIX}F${dst.offset}`;
  }
  const fixed = `${VTZ_PREFIX}F${std.offset}`;
  if (dst === null || std.offset === dst.offset) {
    return fixed;
  }
  const std_rule = posix_rule(std);
  const dst_rule = posix_rule(dst);
  if (std_rule === null || dst_rule === null) {
    return fixed;
  }
  return `${VTZ_PREFIX}R${std.offset}|${dst.offset}|${dst_rule}|${std_rule}`;
}

interface Rule {
  month: number;
  week: number;
  day: number;
  secs: number;
}

interface Zone {
  std: number;
  /** dst is null for a fixed zone. */
  dst: { offset: number; start: Rule; end: Rule } | null;
}

const zones = new Map<string, Zone | null>();

function rule_of(s: string): Rule {
  const [month, week, day, secs] = s.split(".").map(Number);
  return { month: month ?? 1, week: week ?? 1, day: day ?? 0, secs: secs ?? 0 };
}

function read_zone(key: string): Zone | null {
  if (!key.startsWith(VTZ_PREFIX)) {
    return null;
  }
  const body = key.slice(VTZ_PREFIX.length);
  if (body.startsWith("F")) {
    const std = Number(body.slice(1));
    return Number.isFinite(std) ? { std, dst: null } : null;
  }
  const f = body.slice(1).split("|");
  if (body.startsWith("R") && f.length === 4) {
    return {
      std: Number(f[0]),
      dst: { offset: Number(f[1]), start: rule_of(f[2] ?? ""), end: rule_of(f[3] ?? "") },
    };
  }
  return null;
}

/** is_vtz_zone reports whether tz is a zone string made by vtimezone_zone. */
export function is_vtz_zone(tz: string): boolean {
  return tz.startsWith(VTZ_PREFIX);
}

/** The wall-clock moment (as if UTC) of a rule in the given year. */
function rule_wall(r: Rule, year: number): number {
  const first = new Date(Date.UTC(year, r.month - 1, 1)).getUTCDay();
  let d = 1 + ((r.day - first + 7) % 7) + (Math.min(r.week, 4) - 1) * 7;
  if (r.week === 5) {
    const days = new Date(Date.UTC(year, r.month, 0)).getUTCDate();
    while (d + 7 <= days) {
      d += 7;
    }
  }
  return Date.UTC(year, r.month - 1, d) + r.secs * 1000;
}

/** vtz_offset is the zone's offset from UTC at instant t, in milliseconds. */
export function vtz_offset(t: number, key: string): number {
  let z = zones.get(key);
  if (z === undefined) {
    z = read_zone(key);
    zones.set(key, z);
  }
  if (z === null) {
    return 0;
  }
  if (z.dst === null) {
    return z.std * 1000;
  }
  const year = new Date(t + z.std * 1000).getUTCFullYear();
  // The DST start is read in standard time, its end in daylight time.
  const start = rule_wall(z.dst.start, year) - z.std * 1000;
  const end = rule_wall(z.dst.end, year) - z.dst.offset * 1000;
  const in_dst = start < end ? t >= start && t < end : t >= start || t < end;
  return (in_dst ? z.dst.offset : z.std) * 1000;
}
