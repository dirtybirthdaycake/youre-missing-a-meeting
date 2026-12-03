import { describe, expect, it } from "vitest";
import { apply_free_busy, is_free_busy_only, show_as_name } from "../src/freebusy";
import { parse_feed } from "../src/parse";
import { ShowAs } from "../src/settings";
import { fixture, meeting, settings } from "./helpers";

const wide = { timezone: "UTC", from: Date.UTC(2023, 0, 1), until: Date.UTC(2027, 11, 31) };

describe("free/busy", () => {
  it("detects Google, Outlook and summary-less feeds", () => {
    for (const name of ["freebusy_google.ics", "freebusy_outlook.ics", "freebusy_no_summary.ics"]) {
      expect(is_free_busy_only(parse_feed(fixture(name), wide)), name).toBe(true);
    }
    expect(is_free_busy_only(parse_feed(fixture("basic.ics"), wide))).toBe(false);
    expect(is_free_busy_only([])).toBe(false);
  });

  it("names blocks and drops away blocks", () => {
    const s = settings({ CALENDAR_NAME: "Work" });
    const got = apply_free_busy(parse_feed(fixture("freebusy_outlook.ics"), wide), s, 0);
    expect(got.map((m) => m.summary)).toEqual([
      "Busy block on Work",
      "Busy block on Work",
      "Tentative block on Work",
      "Free block on Work",
    ]);
    expect(got.every((m) => m.free_busy && m.occurrence === "")).toBe(true);
    expect(got[0]?.uid).toBe(`freebusy-0-${Date.UTC(2026, 11, 8, 17) / 1000}-${Date.UTC(2026, 11, 8, 17, 30) / 1000}`);
  });

  it("keeps away blocks when asked and names the calendar by number", () => {
    const s = settings({ FREEBUSY_INCLUDE_AWAY: "true" });
    const got = apply_free_busy(parse_feed(fixture("freebusy_outlook.ics"), wide), s, 1);
    expect(got).toHaveLength(6);
    expect(got.map((m) => m.summary)).toContain("Out of office block on Calendar 2");
    expect(got.map((m) => m.summary)).toContain("Working elsewhere block on Calendar 2");
  });

  it("follows the mode", () => {
    const normal = [meeting()];
    expect(apply_free_busy(normal, settings(), 0)).toBe(normal);
    expect(apply_free_busy(normal, settings({ FREEBUSY: "on" }), 0)[0]?.free_busy).toBe(true);
    const blocks = parse_feed(fixture("freebusy_google.ics"), wide);
    expect(apply_free_busy(blocks, settings({ FREEBUSY: "off" }), 0)).toBe(blocks);
  });

  it("names every status", () => {
    expect(show_as_name(ShowAs.Busy)).toBe("Busy");
    expect(show_as_name(ShowAs.Free)).toBe("Free");
  });
});
