import { describe, expect, it } from "vitest";
import {
  clock,
  clock_range,
  day_word,
  is_valid_zone,
  length_text,
  minutes_until,
  rfc3339,
  to_instant,
  wall_clock,
} from "../src/time";

const w = (year: number, month: number, day: number, hour = 0, minute = 0, second = 0) => ({
  year,
  month,
  day,
  hour,
  minute,
  second,
});

describe("time", () => {
  it("knows valid zones", () => {
    expect(is_valid_zone("America/New_York")).toBe(true);
    expect(is_valid_zone("Not/AZone")).toBe(false);
  });

  it("converts wall clock to instants across DST", () => {
    expect(to_instant(w(2024, 1, 15, 10), "America/New_York")).toBe(Date.UTC(2024, 0, 15, 15));
    expect(to_instant(w(2024, 7, 15, 10), "America/New_York")).toBe(Date.UTC(2024, 6, 15, 14));
    // 02:30 does not exist on 2024-03-10 in New York; it lands after the jump.
    expect(to_instant(w(2024, 3, 10, 2, 30), "America/New_York")).toBe(Date.UTC(2024, 2, 10, 7, 30));
    // 01:30 happens twice on 2024-11-03; either reading is a real instant.
    const t = to_instant(w(2024, 11, 3, 1, 30), "America/New_York");
    expect([Date.UTC(2024, 10, 3, 5, 30), Date.UTC(2024, 10, 3, 6, 30)]).toContain(t);
    expect(to_instant(w(2024, 3, 1, 10), "UTC")).toBe(Date.UTC(2024, 2, 1, 10));
  });

  it("reads wall clocks with weekdays", () => {
    const c = wall_clock(Date.UTC(2026, 2, 2, 23, 30), "Asia/Tokyo");
    expect(c).toMatchObject({ year: 2026, month: 3, day: 3, hour: 8, minute: 30, weekday: 2 });
  });

  it("formats clocks like Go", () => {
    expect(clock(Date.UTC(2026, 0, 1, 0, 5), "UTC")).toBe("12:05 AM");
    expect(clock(Date.UTC(2026, 0, 1, 12, 0), "UTC")).toBe("12:00 PM");
    expect(clock(Date.UTC(2026, 0, 1, 15, 4), "UTC")).toBe("3:04 PM");
    expect(clock_range(Date.UTC(2026, 0, 1, 9), Date.UTC(2026, 0, 1, 9, 30), "UTC")).toBe("9:00 AM–9:30 AM");
  });

  it("names days relative to now", () => {
    const now = Date.UTC(2026, 2, 2, 9);
    expect(day_word(Date.UTC(2026, 2, 2, 23), now, "UTC")).toBe("today");
    expect(day_word(Date.UTC(2026, 2, 3, 1), now, "UTC")).toBe("tomorrow");
    expect(day_word(Date.UTC(2026, 2, 5, 1), now, "UTC")).toBe("Thu Mar 5");
  });

  it("formats RFC 3339 with the zone offset", () => {
    expect(rfc3339(Date.UTC(2026, 2, 2, 9), "UTC")).toBe("2026-03-02T09:00:00Z");
    expect(rfc3339(Date.UTC(2026, 2, 2, 9), "America/New_York")).toBe("2026-03-02T04:00:00-05:00");
    expect(rfc3339(Date.UTC(2026, 2, 2, 9), "Asia/Kolkata")).toBe("2026-03-02T14:30:00+05:30");
  });

  it("rounds minutes and lengths", () => {
    expect(minutes_until(5 * 60_000 + 29_000, 0)).toBe(5);
    expect(minutes_until(5 * 60_000 + 31_000, 0)).toBe(6);
    expect(length_text(30 * 60_000)).toBe("30 min");
    expect(length_text(120 * 60_000)).toBe("2 h");
    expect(length_text(90 * 60_000)).toBe("1 h 30 min");
  });
});
