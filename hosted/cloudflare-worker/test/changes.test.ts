import { describe, expect, it } from "vitest";
import { type Change, change_text, compare_snapshot } from "../src/changes";
import { Response } from "../src/settings";
import { HOUR, MINUTE, meeting } from "./helpers";

const now = Date.UTC(2026, 2, 2, 8);
const opts = { now, window_ms: 24 * HOUR, details: true };

describe("compare_snapshot", () => {
  const a = meeting({ uid: "a", summary: "A" });
  const b = meeting({ uid: "b", summary: "B", start: a.start + HOUR, end: a.end + HOUR });

  it("takes the first fetch as the baseline", () => {
    const { next, changes } = compare_snapshot(null, [a, b], opts);
    expect(next.map((e) => e.id)).toEqual(["a", "b"]);
    expect(changes).toEqual([]);
  });

  it("reports added, moved, renamed and location changes", () => {
    const { next: base } = compare_snapshot(null, [a], opts);
    const moved = { ...a, start: a.start + 30 * MINUTE, end: a.end + 30 * MINUTE, summary: "A2", location: "Room 1" };
    const { changes } = compare_snapshot(base, [moved, b], opts);
    expect(changes.map((c) => c.kind).sort()).toEqual(["added", "location_changed", "moved", "renamed"]);
  });

  it("ignores details unless asked", () => {
    const { next: base } = compare_snapshot(null, [a], opts);
    const { changes } = compare_snapshot(base, [{ ...a, summary: "X" }], { ...opts, details: false });
    expect(changes).toEqual([]);
  });

  it("never alerts for declined meetings", () => {
    const declined = (m: typeof a) => ({ ...m, response: Response.Declined });
    // New, already declined.
    expect(compare_snapshot(compare_snapshot(null, [], opts).next, [declined(a)], opts).changes).toEqual([]);
    // Moved, renamed or relocated while declined.
    const { next: base } = compare_snapshot(null, [declined(a), b], opts);
    const moved = { ...declined(a), start: a.start + HOUR, end: a.end + HOUR, summary: "A2", location: "Room 1" };
    expect(compare_snapshot(base, [moved, b], opts).changes).toEqual([]);
    // Gone while declined, for as many fetches as it takes.
    const first = compare_snapshot(base, [b], opts);
    expect(compare_snapshot(first.next, [b], opts).changes).toEqual([]);
  });

  it("does not read declining a meeting as a cancellation", () => {
    const { next: base } = compare_snapshot(null, [a, b], opts);
    let snap = base;
    for (let i = 0; i < 3; i++) {
      const r = compare_snapshot(snap, [{ ...a, response: Response.Declined }, b], opts);
      expect(r.changes).toEqual([]);
      snap = r.next;
    }
    expect(snap.find((e) => e.id === "a")?.declined).toBe(true);
  });

  it("needs two misses before a cancellation", () => {
    const c = meeting({ uid: "c", start: a.start + 2 * HOUR, end: a.end + 2 * HOUR });
    const { next: base } = compare_snapshot(null, [a, b, c], opts);
    const first = compare_snapshot(base, [a, b], opts);
    expect(first.changes).toEqual([]);
    expect(first.next.find((e) => e.id === "c")?.missing).toBe(1);
    const second = compare_snapshot(first.next, [a, b], opts);
    expect(second.changes.map((x) => x.kind)).toEqual(["cancelled"]);
  });

  it("treats an empty or mostly vanished feed as a feed problem", () => {
    const many = [0, 1, 2, 3, 4].map((i) => meeting({ uid: `m${i}`, start: a.start + i * HOUR, end: a.end + i * HOUR }));
    const { next: base } = compare_snapshot(null, many, opts);
    expect(compare_snapshot(base, [], opts)).toEqual({ next: base, changes: [], kept: true });
    expect(compare_snapshot(base, [many[0] as never], opts).changes).toEqual([]);
  });

  it("only alerts inside the window and folds recurring changes", () => {
    const far = meeting({ uid: "far", start: now + 48 * HOUR, end: now + 49 * HOUR });
    const { next: base } = compare_snapshot(null, [a], opts);
    expect(compare_snapshot(base, [a, far], opts).changes).toEqual([]);

    const r1 = meeting({ uid: "r", occurrence: "1", start: a.start, end: a.end });
    const r2 = meeting({ uid: "r", occurrence: "2", start: a.start + HOUR, end: a.end + HOUR });
    const { changes } = compare_snapshot(base, [a, r1, r2], opts);
    expect(changes).toHaveLength(1);
    expect(changes[0]?.count).toBe(2);
  });

  it("tells reused UIDs apart and drops ended meetings", () => {
    const x1 = meeting({ uid: "x" });
    const x2 = meeting({ uid: "x", start: a.start + HOUR, end: a.end + HOUR });
    const ended = meeting({ uid: "old", start: now - 2 * HOUR, end: now - HOUR });
    const { next } = compare_snapshot(null, [x1, x2, ended], opts);
    expect(next).toHaveLength(2);
    expect(next[1]?.id).toBe(`x@${new Date(x2.start).toISOString()}`);
  });
});

describe("change_text", () => {
  const base: Change = {
    kind: "added",
    uid: "u",
    summary: "Standup",
    start: Date.UTC(2026, 2, 2, 10),
    end: Date.UTC(2026, 2, 2, 10, 30),
    prev_start: 0,
    prev_end: 0,
    prev_summary: "",
    location: "",
    free_busy: false,
    count: 1,
  };

  it("words every kind like the desktop app", () => {
    expect(change_text(base, now, "UTC")).toBe("New: Standup today 10:00 AM–10:30 AM");
    expect(change_text({ ...base, free_busy: true }, now, "UTC")).toBe("New or moved: Standup today 10:00 AM–10:30 AM");
    expect(change_text({ ...base, kind: "cancelled" }, now, "UTC")).toBe("Cancelled: Standup today at 10:00 AM");
    expect(change_text({ ...base, kind: "cancelled", free_busy: true, count: 3 }, now, "UTC")).toBe(
      "Cancelled or moved: Standup today at 10:00 AM (3 occurrences)",
    );
    expect(change_text({ ...base, kind: "renamed", prev_summary: "Sync" }, now, "UTC")).toBe(
      "Renamed: Sync → Standup today at 10:00 AM",
    );
    expect(change_text({ ...base, kind: "location_changed" }, now, "UTC")).toBe(
      "Location changed: Standup today at 10:00 AM is now no location",
    );
    expect(change_text({ ...base, kind: "location_changed", location: "Room 2" }, now, "UTC")).toContain("is now Room 2");
  });

  it("describes moves", () => {
    const moved = { ...base, kind: "moved" as const, prev_start: base.start - HOUR, prev_end: base.end - HOUR };
    expect(change_text(moved, now, "UTC")).toBe("Moved: Standup today 9:00 AM → 10:00 AM");
    const longer = { ...moved, prev_end: base.end };
    expect(change_text(longer, now, "UTC")).toBe("Moved: Standup today 9:00 AM–10:30 AM → 10:00 AM–10:30 AM");
    const next_day = { ...moved, start: base.start + 24 * HOUR, end: base.end + 24 * HOUR };
    expect(change_text(next_day, now, "UTC")).toBe("Moved: Standup today 9:00 AM → tomorrow 10:00 AM");
  });
});
