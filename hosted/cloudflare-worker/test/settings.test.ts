import { describe, expect, it } from "vitest";
import { authorization_header, match_id, meeting_key } from "../src/settings";
import { meeting, settings } from "./helpers";

describe("settings", () => {
  it("has safe defaults", () => {
    const s = settings();
    expect(s.feeds).toEqual([]);
    expect(s.reminder_minutes).toEqual([5]);
    expect(s.timezone).toBe("UTC");
    expect(s.skip_free).toBe(true);
    expect(s.skip_all_day).toBe(true);
    expect(s.late_window_minutes).toBe(10);
    expect(s.fetch_interval_minutes).toBe(5);
    expect(s.free_busy).toBe("auto");
    expect(s.change_alerts).toBe(false);
    expect(s.change_window_hours).toBe(24);
  });

  it("reads secrets and variables", () => {
    const s = settings({
      CALENDAR_URL: " https://a.example/1.ics\nhttps://b.example/2.ics ",
      CALENDAR_AUTH: "user:pass",
      WEBHOOK_URL: "https://ntfy.sh/t",
      WEBHOOK_FORMAT: "Slack",
      REMINDER_MINUTES: "10, 1, x, -2",
      TIMEZONE: "Europe/Berlin",
      SKIP_FREE: "no",
      SKIP_ALL_DAY: "",
      LATE_WINDOW_MINUTES: "abc",
      FETCH_INTERVAL_MINUTES: "0",
      FREEBUSY: "ON",
      FREEBUSY_INCLUDE_AWAY: "1",
      FREEBUSY_FIRST_ONLY: "yes",
      CALENDAR_NAME: " Work ",
      CHANGE_ALERTS: "true",
      CHANGE_WINDOW_HOURS: "48",
      CHANGE_ALERT_DETAILS: "on",
    });
    expect(s.feeds.map((f) => f.url)).toEqual(["https://a.example/1.ics", "https://b.example/2.ics"]);
    expect(s.feeds[0]?.authorization).toBe(`Basic ${btoa("user:pass")}`);
    expect(s.webhooks).toEqual([{ url: "https://ntfy.sh/t", format: "slack" }]);
    expect(s.reminder_minutes).toEqual([10, 1]);
    expect(s.timezone).toBe("Europe/Berlin");
    expect(s.skip_free).toBe(false);
    expect(s.skip_all_day).toBe(true);
    expect(s.late_window_minutes).toBe(10);
    expect(s.fetch_interval_minutes).toBe(1);
    expect(s.free_busy).toBe("on");
    expect(s.free_busy_include_away).toBe(true);
    expect(s.free_busy_first_only).toBe(true);
    expect(s.calendar_name).toBe("Work");
    expect(s.change_alerts).toBe(true);
    expect(s.change_window_hours).toBe(48);
    expect(s.change_alert_details).toBe(true);
  });

  it("falls back on bad values", () => {
    const s = settings({ WEBHOOK_FORMAT: "fax", REMINDER_MINUTES: "x", TIMEZONE: "Mars/Base", FREEBUSY: "maybe" });
    expect(s.webhooks).toEqual([]);
    expect(s.reminder_minutes).toEqual([5]);
    expect(s.timezone).toBe("UTC");
    expect(s.free_busy).toBe("auto");
    const f = settings({ WEBHOOK_URL: "https://x", WEBHOOK_FORMAT: "fax" });
    expect(f.webhooks[0]?.format).toBe("ntfy");
  });

  it("builds authorization headers", () => {
    expect(authorization_header(undefined)).toBe("");
    expect(authorization_header("Bearer abc")).toBe("Bearer abc");
    expect(authorization_header("token xyz")).toBe("token xyz");
    expect(authorization_header("abc")).toBe("Bearer abc");
    expect(authorization_header("a:b")).toBe(`Basic ${btoa("a:b")}`);
  });

  it("keys meetings like the desktop app", () => {
    const m = meeting({ uid: "u", start: Date.UTC(2026, 0, 1) });
    expect(meeting_key(m)).toBe(`u@${Date.UTC(2026, 0, 1) / 1000}`);
    expect(match_id(m)).toBe("u");
    expect(match_id({ ...m, occurrence: "20260101T000000Z" })).toBe("u|20260101T000000Z");
  });
});
