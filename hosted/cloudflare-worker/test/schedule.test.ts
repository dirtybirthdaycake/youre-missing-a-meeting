import { describe, expect, it } from "vitest";
import { next_fire_at, pending_reminders, reminder_body, reminder_title, time_range } from "../src/schedule";
import { ShowAs, meeting_key } from "../src/settings";
import { MINUTE, meeting, settings } from "./helpers";

const never = () => false;

describe("pending_reminders", () => {
  const m = meeting();
  const s = settings({ REMINDER_MINUTES: "10,5,1" });

  it("is quiet before the first reminder", () => {
    expect(pending_reminders([m], m.start - 11 * MINUTE, s, never)).toEqual([]);
  });

  it("sends the most urgent due reminder and folds the rest", () => {
    const got = pending_reminders([m], m.start - 4 * MINUTE, s, never);
    expect(got).toHaveLength(1);
    expect(got[0]?.minutes_before).toBe(5);
    expect(got[0]?.superseded).toEqual([10]);
  });

  it("skips what was already sent", () => {
    const sent = (key: string, mins: number) => key === meeting_key(m) && mins !== 1;
    expect(pending_reminders([m], m.start - 4 * MINUTE, s, sent)).toEqual([]);
  });

  it("stops after the late window", () => {
    expect(pending_reminders([m], m.start + 11 * MINUTE, s, never)).toEqual([]);
    expect(pending_reminders([m], m.start + 9 * MINUTE, s, never)).toHaveLength(1);
  });

  it("skips free and all-day meetings unless told not to", () => {
    const free = meeting({ show_as: ShowAs.Free });
    const all_day = meeting({ all_day: true, uid: "ad" });
    const at = m.start - 4 * MINUTE;
    expect(pending_reminders([free, all_day], at, s, never)).toEqual([]);
    const keep = settings({ SKIP_FREE: "false", SKIP_ALL_DAY: "false" });
    expect(pending_reminders([free, all_day], at, keep, never)).toHaveLength(2);
  });

  it("reminds only the first of back-to-back blocks when asked", () => {
    const a = meeting({ uid: "a", free_busy: true, start: m.start - 5 * MINUTE, end: m.start });
    const b = meeting({ uid: "b", free_busy: true });
    const at = m.start - 4 * MINUTE;
    const first_only = settings({ FREEBUSY_FIRST_ONLY: "true" });
    expect(pending_reminders([a, b], at, first_only, never).map((r) => r.meeting.uid)).toEqual(["a"]);
    expect(pending_reminders([a, b], at, settings(), never)).toHaveLength(2);
  });
});

describe("next_fire_at", () => {
  it("finds the next reminder time", () => {
    const m = meeting();
    const s = settings({ REMINDER_MINUTES: "10,5" });
    expect(next_fire_at([m], m.start - 20 * MINUTE, s)).toBe(m.start - 10 * MINUTE);
    expect(next_fire_at([m], m.start - 7 * MINUTE, s)).toBe(m.start - 5 * MINUTE);
    expect(next_fire_at([m], m.start, s)).toBe(Number.POSITIVE_INFINITY);
  });
});

describe("titles", () => {
  const m = meeting();
  const r = { meeting: m, minutes_before: 5, superseded: [] };
  const block = { ...r, meeting: meeting({ free_busy: true, summary: "Busy block on Work" }) };

  it("counts down like the desktop app", () => {
    expect(reminder_title(r, m.start - 5 * MINUTE)).toBe("Meeting in 5 min");
    expect(reminder_title(r, m.start - 10_000)).toBe("Meeting starting now");
    expect(reminder_title(r, m.start + 3 * MINUTE)).toBe("Meeting started 3 min ago");
    expect(reminder_title(block, m.start - 5 * MINUTE)).toBe("Busy block on Work starts in 5 min");
    expect(reminder_title(block, m.start)).toBe("Busy block on Work starting now");
    expect(reminder_title(block, m.start + 2 * MINUTE)).toBe("Busy block on Work started 2 min ago");
  });

  it("bodies are the title or the block's time range", () => {
    expect(reminder_body(r, "UTC")).toBe("Standup");
    expect(reminder_body(block, "UTC")).toBe("10:00 AM–10:30 AM, 30 min");
    expect(time_range(m, "Europe/Berlin")).toBe("11:00 AM–11:30 AM, 30 min");
  });
});
