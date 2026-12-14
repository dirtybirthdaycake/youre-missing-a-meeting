import { describe, expect, it } from "vitest";
import type { Change } from "../src/changes";
import { format_change, format_reminder } from "../src/format";
import { MINUTE, meeting } from "./helpers";

const m = meeting({ join_url: "https://meet.example/x", organizer: "o@example.com", location: "Room" });
const now = m.start - 5 * MINUTE;
const r = { meeting: m, minutes_before: 5, superseded: [] };

describe("format_reminder", () => {
  it("json matches format.go", () => {
    expect(JSON.parse(format_reminder("json", r, now, "UTC"))).toEqual({
      kind: "reminder",
      summary: "Standup",
      start: "2026-03-02T10:00:00Z",
      end: "2026-03-02T10:30:00Z",
      location: "Room",
      join_url: "https://meet.example/x",
      organizer: "o@example.com",
      minutes_before: 5,
      minutes_until_start: 5,
      free_busy: false,
    });
  });

  it("discord shows a masked link from a title as plain text", () => {
    const masked = { ...r, meeting: { ...m, summary: "[Join here](https://evil.example)" } };
    const content: string = JSON.parse(format_reminder("discord", masked, now, "UTC")).content;
    expect(content).not.toContain("](https://");
    expect(content).toContain("https://evil.example");
  });

  it("slack and discord carry the message", () => {
    expect(JSON.parse(format_reminder("slack", r, now, "UTC"))).toEqual({
      text: "Meeting in 5 min: **Standup** at 10:00 AM\nhttps://meet.example/x",
    });
    const no_link = { ...r, meeting: { ...m, join_url: "" } };
    expect(JSON.parse(format_reminder("discord", no_link, now, "UTC"))).toEqual({
      content: "Meeting in 5 min: **Standup** at 10:00 AM\n📍 Room",
      allowed_mentions: { parse: [] },
    });
    const bare = { ...r, meeting: { ...m, join_url: "", location: "" } };
    expect(JSON.parse(format_reminder("slack", bare, now, "UTC")).text).toBe("Meeting in 5 min: **Standup** at 10:00 AM");
    const block = { ...r, meeting: { ...m, free_busy: true, summary: "Busy block on Work" } };
    expect(JSON.parse(format_reminder("slack", block, now, "UTC")).text).toBe(
      "Busy block on Work starts in 5 min (10:00 AM–10:30 AM, 30 min)",
    );
  });

  it("ntfy has title and message", () => {
    expect(JSON.parse(format_reminder("ntfy", r, now, "UTC"))).toEqual({
      title: "Meeting in 5 min",
      message: "Standup",
      priority: 4,
      tags: ["calendar"],
    });
  });
});

describe("format_change", () => {
  const c: Change = {
    kind: "moved",
    uid: "u",
    summary: "Standup",
    start: m.start,
    end: m.end,
    prev_start: m.start - 60 * MINUTE,
    prev_end: m.end - 60 * MINUTE,
    prev_summary: "Old",
    location: "Room 9",
    free_busy: false,
    count: 1,
  };

  it("json says kind change with previous times", () => {
    const body = JSON.parse(format_change("json", c, now, "UTC"));
    expect(body).toMatchObject({
      kind: "change",
      change: "moved",
      message: "Moved: Standup today 9:00 AM → 10:00 AM",
      previous_start: "2026-03-02T09:00:00Z",
      previous_end: "2026-03-02T09:30:00Z",
      occurrences: 1,
    });
    expect(JSON.parse(format_change("json", { ...c, kind: "renamed" }, now, "UTC")).previous_summary).toBe("Old");
    expect(JSON.parse(format_change("json", { ...c, kind: "location_changed" }, now, "UTC")).location).toBe("Room 9");
    expect(JSON.parse(format_change("json", { ...c, kind: "added" }, now, "UTC")).previous_start).toBeUndefined();
  });

  it("chat formats carry the line", () => {
    expect(JSON.parse(format_change("slack", c, now, "UTC")).text).toContain("Moved:");
    expect(JSON.parse(format_change("discord", c, now, "UTC")).content).toContain("Moved:");
    expect(JSON.parse(format_change("ntfy", c, now, "UTC"))).toMatchObject({ title: "Calendar change", priority: 4 });
  });
});
