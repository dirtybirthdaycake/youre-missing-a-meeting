import { describe, expect, it } from "vitest";
import { authorization_header, feed_url, match_id, meeting_key } from "../src/settings";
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

  it("has no warnings for valid or default settings", () => {
    expect(settings().warnings).toEqual([]);
    expect(settings({ TIMEZONE: "Europe/Berlin", WEBHOOK_FORMAT: "Slack", REMINDER_MINUTES: "10, 5", FREEBUSY: "on" }).warnings).toEqual([]);
  });

  it("warns about each fallback with the variable and bad value", () => {
    const s = settings({
      TIMEZONE: "Mars/Olympus",
      WEBHOOK_FORMAT: "teams",
      REMINDER_MINUTES: "15, abc, -3, 5, 5x, 40321",
      FREEBUSY: "maybe",
      WEBHOOK_URL: "https://secret.example/hook?token=s3cret",
    });
    expect(s.timezone).toBe("UTC");
    expect(s.reminder_minutes).toEqual([15, 5]);
    expect(s.warnings).toEqual([
      'WEBHOOK_FORMAT "teams" is not ntfy, slack, discord or json; using ntfy',
      'REMINDER_MINUTES entries ignored: "abc", "-3", "5x", "40321"',
      'TIMEZONE "Mars/Olympus" is not a known time zone; using UTC',
      'FREEBUSY "maybe" is not auto, on or off; using auto',
    ]);
    expect(s.warnings.join()).not.toContain("secret");
  });

  it("names, by number only, feed and webhook links that are not web addresses", () => {
    const s = settings({
      CALENDAR_URL: "webcal://a.example/s3cret.ics ftp://b.example/s3cret.ics",
      WEBHOOK_URL: "ntfy.sh/s3cret https://ntfy.sh/ok mailto:s3cret@example.com",
    });
    expect(s.warnings).toEqual([
      "CALENDAR_URL entry 2 is not an http(s) link; it fails on every run",
      "WEBHOOK_URL entries 1, 3 are not http(s) links; they fail on every run",
    ]);
    expect(s.webhooks).toHaveLength(3);
    expect(s.warnings.join()).not.toContain("s3cret");
  });

  it("warns when no reminder minute is usable and shortens long values", () => {
    const s = settings({ REMINDER_MINUTES: "x", TIMEZONE: "A".repeat(100) });
    expect(s.reminder_minutes).toEqual([5]);
    expect(s.warnings).toContain("REMINDER_MINUTES has no usable entry; using 5");
    expect(s.warnings.find((w) => w.startsWith("TIMEZONE"))).toContain("...");
    expect(settings({ TIMEZONE: "  " }).warnings).toEqual([]);
  });

  it("fetches webcal:// and webcals:// links over https", () => {
    expect(feed_url("webcal://p01-caldav.icloud.com/published/2/abc")).toBe(
      "https://p01-caldav.icloud.com/published/2/abc",
    );
    expect(feed_url("webcals://outlook.office365.com/owa/calendar/x/calendar.ics")).toBe(
      "https://outlook.office365.com/owa/calendar/x/calendar.ics",
    );
    expect(feed_url("WebCal://a.example/1.ics")).toBe("https://a.example/1.ics");
    expect(feed_url("WEBCALS://a.example/1.ics")).toBe("https://a.example/1.ics");
    expect(feed_url("https://a.example/webcal://x")).toBe("https://a.example/webcal://x");
    expect(feed_url("http://a.example/1.ics")).toBe("http://a.example/1.ics");
    const s = settings({ CALENDAR_URL: "webcal://a.example/1.ics WEBCALS://b.example/2.ics https://c.example/3.ics" });
    expect(s.feeds.map((f) => f.url)).toEqual([
      "https://a.example/1.ics",
      "https://b.example/2.ics",
      "https://c.example/3.ics",
    ]);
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
    // UTF-8, like Go's SetBasicAuth; btoa alone threw on these.
    expect(authorization_header("user:密码")).toBe("Basic dXNlcjrlr4bnoIE=");
    expect(authorization_header("user:pässwörd")).toBe("Basic dXNlcjpww6Rzc3fDtnJk");
  });

  it("keys meetings like the desktop app", () => {
    const m = meeting({ uid: "u", start: Date.UTC(2026, 0, 1) });
    expect(meeting_key(m)).toBe(`u@${Date.UTC(2026, 0, 1) / 1000}`);
    expect(match_id(m)).toBe("u");
    expect(match_id({ ...m, occurrence: "20260101T000000Z" })).toBe("u|20260101T000000Z");
  });
});

describe("CHANGE_WINDOW_HOURS", () => {
  it("is capped at four weeks, which bounds how far ahead feeds are expanded", () => {
    expect(settings({ CHANGE_WINDOW_HOURS: "100000" }).change_window_hours).toBe(672);
    expect(settings({ CHANGE_WINDOW_HOURS: "48" }).change_window_hours).toBe(48);
    expect(settings({ CHANGE_WINDOW_HOURS: "0" }).change_window_hours).toBe(1);
  });
});
