import { describe, expect, it } from "vitest";
import { extract_conference_url, extract_url, parse_feed, resolve_zone } from "../src/parse";
import { ShowAs } from "../src/settings";
import { DAY, fixture, ics, vevent } from "./helpers";

// A wide window like the desktop app's, so fixtures with fixed dates parse.
const wide = { timezone: "UTC", from: Date.UTC(2023, 0, 1), until: Date.UTC(2027, 11, 31) };

describe("parse_feed on shared fixtures", () => {
  it("basic.ics", () => {
    const [m, ...rest] = parse_feed(fixture("basic.ics"), wide);
    expect(rest).toHaveLength(0);
    expect(m).toMatchObject({
      uid: "basic-001@test",
      summary: "Weekly Sync",
      start: Date.UTC(2024, 2, 1, 10),
      end: Date.UTC(2024, 2, 1, 10, 30),
      join_url: "https://meet.example.com/abc123",
      organizer: "organizer@example.com",
      all_day: false,
      show_as: ShowAs.Busy,
      occurrence: "",
    });
  });

  it("allday.ics starts at local midnight", () => {
    const [m] = parse_feed(fixture("allday.ics"), { ...wide, timezone: "America/New_York" });
    expect(m?.all_day).toBe(true);
    expect(m?.start).toBe(Date.UTC(2024, 2, 1, 5));
    expect(m?.end).toBe(Date.UTC(2024, 2, 2, 5));
  });

  it("cancelled.ics drops cancelled events", () => {
    const got = parse_feed(fixture("cancelled.ics"), wide);
    expect(got.map((m) => m.summary)).toEqual(["Normal Meeting"]);
  });

  it("cancelled_occurrence.ics drops one occurrence", () => {
    const got = parse_feed(fixture("cancelled_occurrence.ics"), wide);
    expect(got).toHaveLength(7);
    expect(got.some((m) => m.start === Date.UTC(2025, 11, 8, 10))).toBe(false);
  });

  it("duration_only.ics", () => {
    const [m] = parse_feed(fixture("duration_only.ics"), wide);
    expect(m && m.end - m.start).toBe(60 * 60_000);
  });

  it("freebusy.ics reads TRANSP", () => {
    const [m] = parse_feed(fixture("freebusy.ics"), wide);
    expect(m?.show_as).toBe(ShowAs.Free);
  });

  it("moved_occurrence.ics applies the override", () => {
    const got = parse_feed(fixture("moved_occurrence.ics"), wide);
    expect(got).toHaveLength(4);
    const moved = got.find((m) => m.summary === "Weekly Standup (moved)");
    expect(moved?.start).toBe(Date.UTC(2025, 11, 8, 14));
    expect(moved?.occurrence).toBe("20251208T100000Z");
    expect(got.some((m) => m.start === Date.UTC(2025, 11, 8, 10))).toBe(false);
  });

  it("no_uid.ics gets a synthetic UID", () => {
    const [m] = parse_feed(fixture("no_uid.ics"), wide);
    expect(m?.uid).toBe("noid-Meeting Without UID");
  });

  it("recurring_weekly.ics expands every occurrence", () => {
    const got = parse_feed(fixture("recurring_weekly.ics"), wide);
    expect(got).toHaveLength(8);
    expect(got[1]?.start).toBe(Date.UTC(2025, 11, 8, 10));
    expect(got[0]?.occurrence).toBe("20251201T100000Z");
  });

  it("exdate_list.ics excludes every date on a multi-date EXDATE line", () => {
    const got = parse_feed(fixture("exdate_list.ics"), wide);
    const starts = (uid: string) => got.filter((m) => m.uid === uid).map((m) => m.start);
    // Same occurrences as the desktop TestExDateList (#93).
    expect(starts("exdate-list-utc@test")).toEqual([
      Date.UTC(2026, 10, 2, 10),
      Date.UTC(2026, 10, 5, 10),
      Date.UTC(2026, 10, 6, 10),
    ]);
    expect(starts("exdate-list-tzid@test")).toEqual([
      Date.UTC(2026, 10, 2, 8),
      Date.UTC(2026, 10, 4, 8),
      Date.UTC(2026, 10, 6, 8),
    ]);
    expect(starts("exdate-list-date@test")).toEqual([
      Date.UTC(2026, 10, 2),
      Date.UTC(2026, 10, 3),
      Date.UTC(2026, 10, 5),
    ]);
  });

  it("windows_tz.ics resolves Windows zone names", () => {
    const [m] = parse_feed(fixture("windows_tz.ics"), wide);
    expect(m?.start).toBe(Date.UTC(2024, 2, 1, 15));
  });

  it("freebusy_outlook.ics reads busy status", () => {
    const got = parse_feed(fixture("freebusy_outlook.ics"), wide);
    expect(got).toHaveLength(6);
    expect(got[0]?.start).toBe(Date.UTC(2026, 11, 8, 17));
    expect(got.map((m) => m.show_as)).toEqual([
      ShowAs.Busy,
      ShowAs.Busy,
      ShowAs.Tentative,
      ShowAs.WorkingElsewhere,
      ShowAs.OOF,
      ShowAs.Free,
    ]);
    expect(got.every((m) => m.placeholder)).toBe(true);
  });

  it("freebusy_no_summary.ics are placeholders", () => {
    const got = parse_feed(fixture("freebusy_no_summary.ics"), wide);
    expect(got).toHaveLength(3);
    expect(got.every((m) => m.placeholder)).toBe(true);
  });
});

describe("parse_feed details", () => {
  it("only returns meetings inside the window", () => {
    const from = Date.UTC(2025, 11, 14);
    const got = parse_feed(fixture("recurring_weekly.ics"), { timezone: "UTC", from, until: from + 9 * DAY });
    expect(got.map((m) => m.start)).toEqual([Date.UTC(2025, 11, 15, 10), Date.UTC(2025, 11, 22, 10)]);
  });

  it("expands in the event's zone across DST", () => {
    const feed = ics([
      vevent([
        "UID:dst@test",
        "SUMMARY:Standup",
        "DTSTART;TZID=America/New_York:20240305T090000",
        "DTEND;TZID=America/New_York:20240305T091500",
        "RRULE:FREQ=WEEKLY;COUNT=2",
      ]),
    ]);
    const got = parse_feed(feed, wide);
    expect(got.map((m) => m.start)).toEqual([Date.UTC(2024, 2, 5, 14), Date.UTC(2024, 2, 12, 13)]);
  });

  it("honours EXDATE and floating times", () => {
    const feed = ics([
      vevent([
        "UID:ex@test",
        "SUMMARY:Daily",
        "DTSTART:20240301T090000",
        "DTEND:20240301T093000",
        "RRULE:FREQ=DAILY;COUNT=3",
        "EXDATE:20240302T090000",
      ]),
    ]);
    const got = parse_feed(feed, { ...wide, timezone: "Europe/Berlin" });
    expect(got.map((m) => m.start)).toEqual([Date.UTC(2024, 2, 1, 8), Date.UTC(2024, 2, 3, 8)]);
  });

  it("keeps the highest SEQUENCE and orphan overrides", () => {
    const feed = ics([
      vevent(["UID:a", "SUMMARY:Old", "SEQUENCE:1", "DTSTART:20240301T100000Z", "DTEND:20240301T110000Z"]),
      vevent(["UID:a", "SUMMARY:New", "SEQUENCE:2", "DTSTART:20240301T100000Z", "DTEND:20240301T110000Z"]),
      vevent([
        "UID:orphan",
        "SUMMARY:Override",
        "RECURRENCE-ID:20240305T100000Z",
        "DTSTART:20240305T120000Z",
        "DTEND:20240305T123000Z",
      ]),
      vevent(["UID:nostart", "SUMMARY:Broken"]),
      vevent(["SUMMARY:", "DTSTART:20240310T100000Z"]),
    ]);
    const got = parse_feed(feed, wide);
    expect(got.map((m) => m.summary)).toEqual(["New", "Override", ""]);
    expect(got[1]?.occurrence).toBe("20240305T100000Z");
    expect(got[2]?.uid).toBe("noid-unknown");
    expect(got[2]?.end).toBe(got[2]?.start);
  });

  it("finds join links in URL and DESCRIPTION", () => {
    const feed = ics([
      vevent([
        "UID:u",
        "SUMMARY:With URL",
        "DTSTART:20240301T100000Z",
        "URL:https://example.com/page",
        "ORGANIZER:MAILTO:o@example.com",
      ]),
      vevent([
        "UID:d",
        "SUMMARY:With description",
        "DTSTART:20240302T100000Z",
        "DESCRIPTION:Agenda https://docs.example.com/a then <https://us02web.zoom.us/j/123>",
      ]),
    ]);
    const [u, d] = parse_feed(feed, wide);
    expect(u?.join_url).toBe("https://example.com/page");
    expect(u?.organizer).toBe("o@example.com");
    expect(d?.join_url).toBe("https://us02web.zoom.us/j/123");
    expect(d?.placeholder).toBe(false);
  });

  it("stops a runaway rule", () => {
    const feed = ics([
      vevent(["UID:s", "SUMMARY:Every second", "DTSTART:20240301T100000Z", "DTEND:20240301T100001Z", "RRULE:FREQ=SECONDLY"]),
    ]);
    const got = parse_feed(feed, { timezone: "UTC", from: Date.UTC(2024, 2, 1), until: Date.UTC(2024, 2, 2) });
    expect(got.length).toBeLessThanOrEqual(20_000);
    expect(got.length).toBeGreaterThan(0);
  });
});

describe("helpers", () => {
  it("resolves zones", () => {
    expect(resolve_zone('"Eastern Standard Time"', "UTC")).toBe("America/New_York");
    expect(resolve_zone("Europe/Paris", "UTC")).toBe("Europe/Paris");
    expect(resolve_zone("Nowhere Standard Time", "Asia/Tokyo")).toBe("Asia/Tokyo");
    expect(resolve_zone("", "UTC")).toBe("UTC");
  });

  it("extracts URLs", () => {
    expect(extract_url("Room 4 (https://x.example/a), then")).toBe("https://x.example/a");
    expect(extract_url("ftp://x.example nothing")).toBe("");
    expect(extract_conference_url("see https://a.example and https://meet.google.com/abc")).toBe(
      "https://meet.google.com/abc",
    );
    expect(extract_conference_url("see https://a.example only")).toBe("https://a.example");
    expect(extract_conference_url("nothing here")).toBe("");
  });
});

describe("feed VTIMEZONE definitions", () => {
  const opts = { timezone: "Asia/Tokyo", from: Date.UTC(2024, 0, 1), until: Date.UTC(2024, 11, 31) };
  const starts = (ics: string) => parse_feed(ics, opts).map((m) => new Date(m.start).toISOString());

  it("reads a custom TZID from the feed, as the desktop app does", () => {
    expect(starts(fixture("custom_tz.ics"))).toEqual(["2024-01-15T09:00:00.000Z", "2024-07-15T08:00:00.000Z"]);
  });

  const feed = (zone: string, body = "DTSTART;TZID=Custom:20240715T100000") =>
    `BEGIN:VCALENDAR\r\nVERSION:2.0\r\n${zone}BEGIN:VEVENT\r\nUID:a\r\nSUMMARY:x\r\n${body}\r\nDURATION:PT1H\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n`;
  const block = (std: string, dst: string, tzid = "Custom") =>
    `BEGIN:VTIMEZONE\r\nTZID:${tzid}\r\n${std}${dst}END:VTIMEZONE\r\n`;
  const std = (off: string, rule = "", start = "16010101T030000") =>
    `BEGIN:STANDARD\r\nDTSTART:${start}\r\nTZOFFSETFROM:+0000\r\nTZOFFSETTO:${off}\r\n${rule}END:STANDARD\r\n`;
  const dst = (off: string, rule = "", start = "16010101T020000") =>
    `BEGIN:DAYLIGHT\r\nDTSTART:${start}\r\nTZOFFSETFROM:+0000\r\nTZOFFSETTO:${off}\r\n${rule}END:DAYLIGHT\r\n`;

  it("falls back to the user's zone when the feed defines nothing usable", () => {
    expect(starts(feed(""))).toEqual(["2024-07-15T01:00:00.000Z"]); // Tokyo
    expect(starts(feed(block("BEGIN:STANDARD\r\nEND:STANDARD\r\n", "")))).toEqual(["2024-07-15T01:00:00.000Z"]);
  });

  it("uses a fixed offset, or one DAYLIGHT block alone", () => {
    expect(starts(feed(block(std("-0500"), "")))).toEqual(["2024-07-15T15:00:00.000Z"]);
    expect(starts(feed(block("", dst("+053000"))))).toEqual(["2024-07-15T04:30:00.000Z"]);
    expect(starts(feed(block(std("+0100"), dst("+0100", "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU\r\n"))))).toEqual([
      "2024-07-15T09:00:00.000Z",
    ]);
  });

  it("follows a northern yearly rule in every year, with BYMONTHDAY weeks", () => {
    const z = block(
      std("-0500", "RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU\r\n", "20071104T020000"),
      dst("-0400", "RRULE:FREQ=YEARLY;BYMONTH=3;BYMONTHDAY=8,9,10,11,12,13,14;BYDAY=SU\r\n", "20070311T020000"),
    );
    const at = (d: string) => starts(feed(z, `DTSTART;TZID=Custom:${d}T120000`))[0];
    expect(at("20240309")).toBe("2024-03-09T17:00:00.000Z"); // before the 2nd Sunday
    expect(at("20240316")).toBe("2024-03-16T16:00:00.000Z");
    expect(at("20241102")).toBe("2024-11-02T16:00:00.000Z");
    expect(at("20241104")).toBe("2024-11-04T17:00:00.000Z");
  });

  it("follows a southern rule that wraps the new year", () => {
    const z = block(
      std("+1000", "RRULE:FREQ=YEARLY;BYMONTH=4;BYDAY=1SU\r\n", "20080406T030000"),
      dst("+1100", "RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=1SU\r\n", "20081005T020000"),
    );
    const at = (d: string) => starts(feed(z, `DTSTART;TZID=Custom:${d}T120000`))[0];
    expect(at("20240115")).toBe("2024-01-15T01:00:00.000Z");
    expect(at("20240715")).toBe("2024-07-15T02:00:00.000Z");
    expect(at("20241215")).toBe("2024-12-15T01:00:00.000Z");
  });

  it("refuses rules it cannot express and keeps the standard offset", () => {
    for (const rule of [
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=SU\r\n", // no week
      "RRULE:FREQ=YEARLY;INTERVAL=2;BYMONTH=3;BYDAY=1SU\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=1SU;UNTIL=20300101T000000Z\r\n",
      "RRULE:FREQ=MONTHLY;BYMONTH=3;BYDAY=1SU\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=13;BYDAY=1SU\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=1XX\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=9SU\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=\r\n",
      "RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=SU;BYMONTHDAY=2,3,4,5,6,7,8\r\n",
      "",
    ]) {
      const z = block(std("+0100", "RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU\r\n"), dst("+0200", rule));
      expect(starts(feed(z))).toEqual(["2024-07-15T09:00:00.000Z"]);
    }
  });

  it("uses the latest observance and skips unreadable ones", () => {
    const z = block(
      std("+0900", "", "19700101T000000") + std("+0100", "", "20000101T000000") + std("bogus", "", "20200101T000000"),
      "",
    );
    expect(starts(feed(z))).toEqual(["2024-07-15T09:00:00.000Z"]);
  });

  it("keeps IANA and Windows names ahead of a same-named VTIMEZONE", () => {
    const z = block(std("+0100"), "", "Eastern Standard Time");
    expect(starts(feed(z, "DTSTART;TZID=Eastern Standard Time:20240715T100000"))).toEqual(["2024-07-15T14:00:00.000Z"]);
  });

  it("reads EXDATE and quoted TZIDs in a custom zone, and a zone after the events", () => {
    const ics =
      "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:a\r\nSUMMARY:x\r\nDTSTART;TZID=\"Custom\":20240715T100000\r\n" +
      "RRULE:FREQ=DAILY;COUNT=3\r\nEXDATE;TZID=Custom:20240716T100000\r\nDURATION:PT1H\r\nEND:VEVENT\r\n" +
      "BEGIN:VTIMEZONE\r\nTZID:\"Custom\"\r\n" + std("+0100") + "END:VTIMEZONE\r\nEND:VCALENDAR\r\n";
    // The zone comes after the event in this feed, so it still applies.
    expect(parse_feed(ics, opts).map((m) => new Date(m.start).toISOString())).toEqual([
      "2024-07-15T09:00:00.000Z",
      "2024-07-17T09:00:00.000Z",
    ]);
  });
});
