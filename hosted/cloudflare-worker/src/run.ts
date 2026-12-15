import { type SnapshotEntry, compare_snapshot } from "./changes";
import { type FeedCache, hash, horizon_ms, load_feed, reexpand_after } from "./feed";
import { format_change, format_reminder } from "./format";
import { is_remindable, next_fire_at, pending_reminders } from "./schedule";
import { type Fetcher, send } from "./send";
import { type Env, type Meeting, type Settings, load_settings, meeting_key } from "./settings";

const MINUTE = 60_000;
/** sent markers outlive any late window comfortably. */
const sent_ttl_seconds = 3 * 24 * 60 * 60;

interface SnapshotRecord {
  url_hash: string;
  entries: SnapshotEntry[];
  /** until: how far ahead the entries' meetings reached (absent in old records). */
  until?: number;
}

export interface RunResult {
  reminders: number;
  changes: number;
  errors: string[];
  /** warnings: settings that fell back to a default. */
  warnings: string[];
}

/**
 * sent_ttl is how long a sent mark must live: until the meeting can no
 * longer be due (its start plus the late window) and a day more, and never
 * less than sent_ttl_seconds. A fixed three days let a mark for a reminder
 * set further ahead (REMINDER_MINUTES=10080, a week) expire while the
 * reminder was still due, so it went out again every three days.
 */
export function sent_ttl(m: Meeting, now: number, s: Settings): number {
  const due_until = m.start + Math.max(1, s.late_window_minutes) * MINUTE + 24 * 60 * MINUTE;
  return Math.max(sent_ttl_seconds, Math.ceil((due_until - now) / 1000));
}

function sent_key(key: string, minutes: number): string {
  return `sent:${key}:${minutes}`;
}

/** deliver sends body to every webhook; it succeeds if any webhook took it. */
async function deliver(fetcher: Fetcher, s: Settings, body: (format: Settings["webhooks"][number]["format"]) => string, errors: string[]): Promise<boolean> {
  let any_ok = false;
  for (const wh of s.webhooks) {
    try {
      await send(fetcher, wh, body(wh.format));
      any_ok = true;
    } catch (e) {
      errors.push(`webhook: ${String(e)}`);
    }
  }
  return any_ok;
}

/** due_window: meetings whose reminders could be due at now. */
function could_be_due(m: Meeting, now: number, s: Settings): boolean {
  const earliest = Math.max(...s.reminder_minutes);
  return now >= m.start - earliest * MINUTE && now <= m.start + s.late_window_minutes * MINUTE;
}

async function run_feed(env: Env, fetcher: Fetcher, s: Settings, idx: number, now: number, result: RunResult): Promise<void> {
  const feed = s.feeds[idx];
  if (feed === undefined) {
    return;
  }
  const cache_key = `feed:${idx}`;
  const cache = await env.STATE.get<FeedCache>(cache_key, "json");
  const next_fire = next_fire_at(cache?.meetings ?? [], now, s);
  const loaded = await load_feed(fetcher, feed.url, feed.authorization, idx, cache, now, s, next_fire);
  if (loaded.error !== "") {
    result.errors.push(`calendar ${idx + 1}: ${loaded.error}`);
  }
  if (loaded.cache !== null) {
    await env.STATE.put(cache_key, JSON.stringify(loaded.cache));
  }
  const meetings = loaded.meetings;

  // Reminders. Read the sent markers first, so the schedule check itself
  // stays synchronous. Only reminders whose time has come are asked about,
  // and only for meetings that get reminders: this runs every minute, and
  // KV's free tier allows 100,000 reads a day.
  const sent = new Set<string>();
  for (const m of meetings) {
    if (!could_be_due(m, now, s) || !is_remindable(m, s)) {
      continue;
    }
    for (const mins of s.reminder_minutes) {
      if (now < m.start - mins * MINUTE) {
        continue;
      }
      const k = sent_key(meeting_key(m), mins);
      if ((await env.STATE.get(k)) !== null) {
        sent.add(k);
      }
    }
  }
  const due = pending_reminders(
    meetings.filter((m) => could_be_due(m, now, s)),
    now,
    s,
    (key, mins) => sent.has(sent_key(key, mins)),
  );
  for (const r of due) {
    // Claim before sending so an overlapping run skips it; release the
    // claim if no webhook took the reminder, so the next run retries.
    const keys = [r.minutes_before, ...r.superseded].map((mins) => sent_key(meeting_key(r.meeting), mins));
    const ttl = sent_ttl(r.meeting, now, s);
    for (const k of keys) {
      await env.STATE.put(k, "1", { expirationTtl: ttl });
    }
    const ok = await deliver(fetcher, s, (format) => format_reminder(format, r, now, s.timezone), result.errors);
    if (ok) {
      result.reminders++;
    } else {
      for (const k of keys) {
        await env.STATE.delete(k);
      }
    }
  }

  // Change alerts, compared on every run where the feed answered.
  if (!s.change_alerts || !loaded.fetched) {
    return;
  }
  const snap_key = `snapshot:${idx}`;
  const url_hash = await hash(feed.url);
  const stored = await env.STATE.get<SnapshotRecord>(snap_key, "json");
  let prev: SnapshotEntry[] | null = null;
  let prev_until: number | undefined;
  if (stored !== null && stored.url_hash === url_hash) {
    prev = stored.entries;
    prev_until = stored.until;
  }
  const { next, changes, kept } = compare_snapshot(prev, meetings, {
    now,
    window_ms: s.change_window_hours * 60 * MINUTE,
    details: s.change_alert_details,
    prev_until,
  });
  // The meetings reach horizon_ms past their expansion, which is this run's
  // or the cached one's.
  let until: number | undefined = loaded.expanded_at + horizon_ms(s);
  if (kept) {
    until = prev_until;
  }
  // Keep the stored reach until it is reexpand_after behind, so a feed whose
  // bytes change on every fetch (Outlook stamps each copy) does not rewrite
  // the snapshot on every run: KV's free tier allows 1,000 writes a day. A
  // reach that low still lies past the change window, so no alert is lost.
  if (until !== undefined && prev_until !== undefined && until >= prev_until && until - prev_until < reexpand_after) {
    until = prev_until;
  }
  const record = JSON.stringify({ url_hash, entries: next, until });
  if (stored === null || JSON.stringify(stored) !== record) {
    await env.STATE.put(snap_key, record);
  }
  for (const c of changes) {
    if (await deliver(fetcher, s, (format) => format_change(format, c, now, s.timezone), result.errors)) {
      result.changes++;
    }
  }
}

/** run_once is one cron tick: every feed, every due reminder, every change. */
export async function run_once(env: Env, now: number, fetcher: Fetcher): Promise<RunResult> {
  const s = load_settings(env);
  const result: RunResult = { reminders: 0, changes: 0, errors: [], warnings: s.warnings };
  if (s.feeds.length === 0 || s.webhooks.length === 0) {
    result.errors.push("set the CALENDAR_URL and WEBHOOK_URL secrets");
    return result;
  }
  for (let i = 0; i < s.feeds.length; i++) {
    await run_feed(env, fetcher, s, i, now, result);
  }
  return result;
}
