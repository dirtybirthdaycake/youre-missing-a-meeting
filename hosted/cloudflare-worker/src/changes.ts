import { type Meeting, Response, match_id, meeting_key } from "./settings";
import { clock, clock_range, day_word, same_day } from "./time";

const min_entries_for_vanish_check = 4;

export type ChangeKind = "added" | "moved" | "cancelled" | "renamed" | "location_changed";

export interface SnapshotEntry {
  id: string;
  key: string;
  uid: string;
  summary: string;
  location: string;
  start: number;
  end: number;
  free_busy: boolean;
  /**
   * declined: the owner declined the meeting. Such meetings stay in the
   * snapshot (so declining is not read as a cancellation) but never alert.
   */
  declined?: boolean;
  /** missing: consecutive fetches the meeting was absent from. */
  missing: number;
}

export interface Change {
  kind: ChangeKind;
  uid: string;
  summary: string;
  start: number;
  end: number;
  prev_start: number;
  prev_end: number;
  prev_summary: string;
  location: string;
  free_busy: boolean;
  count: number;
}

export interface CompareOptions {
  now: number;
  window_ms: number;
  details: boolean;
  /**
   * prev_until: how far ahead the previous snapshot's meetings reached, or
   * undefined when not recorded. A meeting starting after it was never
   * visible, so coming into view is not an addition (a recurring meeting's
   * next occurrence, or the far end of the window after a feed outage).
   */
  prev_until?: number;
}

function live_entries(meetings: Meeting[], now: number): SnapshotEntry[] {
  const seen = new Set<string>();
  const out: SnapshotEntry[] = [];
  for (const m of meetings) {
    if (m.end <= now) {
      continue;
    }
    let id = match_id(m);
    if (seen.has(id)) {
      id += `@${new Date(m.start).toISOString()}`;
    }
    seen.add(id);
    out.push({
      id,
      key: meeting_key(m),
      uid: m.uid,
      summary: m.summary,
      location: m.location,
      start: m.start,
      end: m.end,
      free_busy: m.free_busy,
      declined: m.response === Response.Declined,
      missing: 0,
    });
  }
  return out;
}

function change_from(kind: ChangeKind, e: SnapshotEntry): Change {
  return {
    kind,
    uid: e.uid,
    summary: e.summary,
    start: e.start,
    end: e.end,
    prev_start: 0,
    prev_end: 0,
    prev_summary: "",
    location: "",
    free_busy: e.free_busy,
    count: 1,
  };
}

function summarize(changes: Change[]): Change[] {
  const sorted = [...changes].sort((a, b) => a.start - b.start);
  const index = new Map<string, Change>();
  const out: Change[] = [];
  for (const c of sorted) {
    const k = `${c.kind}\u0000${c.uid}`;
    const existing = index.get(k);
    if (existing !== undefined) {
      existing.count++;
      continue;
    }
    index.set(k, c);
    out.push(c);
  }
  return out;
}

/**
 * compare_snapshot is CompareSnapshot from changes.go: it returns the next
 * snapshot and the changes worth an alert. prev === null is the first run
 * (no alerts); an empty fetch or one where most meetings vanished at once
 * is a feed problem (old snapshot kept, no alerts); a meeting must be missing
 * twice in a row to count as cancelled. Declined meetings are tracked but
 * never alerted on, as in changes.go. kept is true when the old snapshot was
 * kept because of a feed problem.
 */
export function compare_snapshot(
  prev: SnapshotEntry[] | null,
  meetings: Meeting[],
  opts: CompareOptions,
): { next: SnapshotEntry[]; changes: Change[]; kept: boolean } {
  const now = opts.now;
  const current = live_entries(meetings, now);
  if (prev === null) {
    return { next: current, changes: [], kept: false };
  }
  const old = prev.filter((e) => e.end > now);
  if (current.length === 0 && old.length > 0) {
    return { next: old, changes: [], kept: true };
  }
  const by_id = new Map(current.map((e) => [e.id, e]));
  const old_ids = new Set(old.map((e) => e.id));
  const vanished = old.filter((e) => !by_id.has(e.id)).length;
  if (old.length >= min_entries_for_vanish_check && vanished * 2 > old.length) {
    return { next: old, changes: [], kept: true };
  }
  const in_window = (start: number, end: number) => end > now && start <= now + opts.window_ms;

  const changes: Change[] = [];
  const next = [...current];
  for (const cur of current) {
    const unseen = opts.prev_until !== undefined && cur.start > opts.prev_until;
    if (!old_ids.has(cur.id) && cur.declined !== true && !unseen && in_window(cur.start, cur.end)) {
      changes.push(change_from("added", cur));
    }
  }
  for (const was of old) {
    const cur = by_id.get(was.id);
    if (cur === undefined) {
      const missing = was.missing + 1;
      if (missing < 2) {
        next.push({ ...was, missing });
        continue;
      }
      if (was.declined !== true && in_window(was.start, was.end)) {
        changes.push(change_from("cancelled", was));
      }
      continue;
    }
    if (cur.declined === true || (!in_window(cur.start, cur.end) && !in_window(was.start, was.end))) {
      continue;
    }
    if (cur.start !== was.start || cur.end !== was.end) {
      const c = change_from("moved", cur);
      c.prev_start = was.start;
      c.prev_end = was.end;
      changes.push(c);
    }
    if (opts.details && cur.summary !== was.summary) {
      const c = change_from("renamed", cur);
      c.prev_summary = was.summary;
      changes.push(c);
    }
    if (opts.details && cur.location !== was.location) {
      const c = change_from("location_changed", cur);
      c.location = cur.location;
      changes.push(c);
    }
  }
  next.sort((a, b) => a.start - b.start);
  return { next, changes: summarize(changes), kept: false };
}

function moved_text(c: Change, now: number, tz: string): string {
  const same_length = c.end - c.start === c.prev_end - c.prev_start;
  let from = clock(c.prev_start, tz);
  let to = clock(c.start, tz);
  if (!same_length) {
    from = clock_range(c.prev_start, c.prev_end, tz);
    to = clock_range(c.start, c.end, tz);
  }
  if (!same_day(c.prev_start, c.start, tz)) {
    return `${day_word(c.prev_start, now, tz)} ${from} → ${day_word(c.start, now, tz)} ${to}`;
  }
  return `${day_word(c.start, now, tz)} ${from} → ${to}`;
}

/** change_text is the alert line, e.g. "Moved: Standup today 10:00 AM → 10:30 AM". */
export function change_text(c: Change, now: number, tz: string): string {
  let s: string;
  const day = day_word(c.start, now, tz);
  switch (c.kind) {
    case "added": {
      let label = "New";
      if (c.free_busy) {
        label = "New or moved";
      }
      s = `${label}: ${c.summary} ${day} ${clock_range(c.start, c.end, tz)}`;
      break;
    }
    case "cancelled": {
      let label = "Cancelled";
      if (c.free_busy) {
        label = "Cancelled or moved";
      }
      s = `${label}: ${c.summary} ${day} at ${clock(c.start, tz)}`;
      break;
    }
    case "moved":
      s = `Moved: ${c.summary} ${moved_text(c, now, tz)}`;
      break;
    case "renamed":
      s = `Renamed: ${c.prev_summary} → ${c.summary} ${day} at ${clock(c.start, tz)}`;
      break;
    default: {
      let where = c.location;
      if (where === "") {
        where = "no location";
      }
      s = `Location changed: ${c.summary} ${day} at ${clock(c.start, tz)} is now ${where}`;
    }
  }
  if (c.count > 1) {
    s += ` (${c.count} occurrences)`;
  }
  return s;
}
