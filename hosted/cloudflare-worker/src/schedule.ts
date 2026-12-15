import { type Meeting, Response, type Settings, ShowAs, meeting_key } from "./settings";
import { clock_range, length_text, minutes_until } from "./time";

const MINUTE = 60_000;

export interface Reminder {
  meeting: Meeting;
  minutes_before: number;
  /** superseded: other due reminders folded into this one. */
  superseded: number[];
}

/**
 * is_remindable applies the filters, as IsRemindable in schedule.go: a
 * meeting the owner declined is never reminded, and an invitation not yet
 * answered is kept even when it is marked free.
 */
export function is_remindable(m: Meeting, s: Settings): boolean {
  if (m.response === Response.Declined) {
    return false;
  }
  const pending = m.response === Response.NeedsAction || m.response === Response.Tentative;
  if (s.skip_free && m.show_as === ShowAs.Free && !pending) {
    return false;
  }
  return !s.skip_all_day || !m.all_day;
}

function follows_back_to_back(m: Meeting, all: Meeting[], s: Settings): boolean {
  const key = meeting_key(m);
  return all.some((o) => o.free_busy && meeting_key(o) !== key && o.end === m.start && is_remindable(o, s));
}

/**
 * pending_reminders returns the reminders due at now, as PendingReminders in
 * schedule.go: a reminder is due from start - N until the late window after
 * the start, and only the most urgent due reminder per meeting is sent.
 */
export function pending_reminders(
  meetings: Meeting[],
  now: number,
  s: Settings,
  already_sent: (key: string, minutes: number) => boolean,
): Reminder[] {
  const late = Math.max(1, s.late_window_minutes) * MINUTE;
  const out: Reminder[] = [];
  for (const m of meetings) {
    if (now > m.start + late) {
      continue;
    }
    if (!is_remindable(m, s)) {
      continue;
    }
    const key = meeting_key(m);
    const due = s.reminder_minutes
      .filter((mins) => now >= m.start - mins * MINUTE && !already_sent(key, mins))
      .sort((a, b) => a - b);
    const first = due[0];
    if (first === undefined) {
      continue;
    }
    // Checked only for a meeting with a reminder due: the scan is over every
    // meeting, and doing it for each one made a run quadratic in the feed.
    if (m.free_busy && s.free_busy_first_only && follows_back_to_back(m, meetings, s)) {
      continue;
    }
    out.push({ meeting: m, minutes_before: first, superseded: due.slice(1) });
  }
  return out;
}

/** next_fire_at is the earliest reminder time after now, or Infinity. */
export function next_fire_at(meetings: Meeting[], now: number, s: Settings): number {
  let next = Number.POSITIVE_INFINITY;
  for (const m of meetings) {
    for (const mins of s.reminder_minutes) {
      const at = m.start - mins * MINUTE;
      if (at > now && at < next) {
        next = at;
      }
    }
  }
  return next;
}

/** reminder_title is "Meeting in 5 min", "Meeting starting now", ... */
export function reminder_title(r: Reminder, now: number): string {
  const until = r.meeting.start - now;
  const mins = minutes_until(r.meeting.start, now);
  let subject = "Meeting";
  if (r.meeting.free_busy) {
    subject = r.meeting.summary;
  }
  if (until >= 30_000) {
    if (r.meeting.free_busy) {
      return `${subject} starts in ${mins} min`;
    }
    return `${subject} in ${mins} min`;
  }
  if (until > -MINUTE) {
    return `${subject} starting now`;
  }
  return `${subject} started ${Math.trunc(-until / MINUTE)} min ago`;
}

/** time_range is "10:00 AM–10:30 AM, 30 min". */
export function time_range(m: Meeting, tz: string): string {
  return `${clock_range(m.start, m.end, tz)}, ${length_text(m.end - m.start)}`;
}

/** reminder_body is the meeting title, or a block's time range. */
export function reminder_body(r: Reminder, tz: string): string {
  if (r.meeting.free_busy) {
    return time_range(r.meeting, tz);
  }
  return r.meeting.summary;
}
