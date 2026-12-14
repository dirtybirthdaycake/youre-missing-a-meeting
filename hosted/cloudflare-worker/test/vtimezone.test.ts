import { describe, expect, it } from "vitest";
import { VTZ_PREFIX, vtimezone_zone, vtz_offset } from "../src/vtimezone";

const HOUR = 3_600_000;

const eastern_std = { dtstart: "19701101T020000", offset: -5 * 3600, rrule: "FREQ=YEARLY;BYMONTH=11;BYDAY=1SU" };
const eastern_dst = { dtstart: "19700308T020000", offset: -4 * 3600, rrule: "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU" };

describe("vtimezone_zone", () => {
  it("follows yearly DST rules", () => {
    const key = vtimezone_zone([eastern_std], [eastern_dst]);
    expect(key).not.toBeNull();
    expect(vtz_offset(Date.UTC(2026, 0, 15), key ?? "")).toBe(-5 * HOUR);
    expect(vtz_offset(Date.UTC(2026, 6, 15), key ?? "")).toBe(-4 * HOUR);
    // 2026-03-08 02:00 EST is 07:00 UTC: an hour before is still standard.
    expect(vtz_offset(Date.UTC(2026, 2, 8, 6), key ?? "")).toBe(-5 * HOUR);
    expect(vtz_offset(Date.UTC(2026, 2, 8, 7), key ?? "")).toBe(-4 * HOUR);
  });

  it("reads a zone it cannot follow as a fixed offset", () => {
    expect(vtimezone_zone([], [])).toBeNull();
    expect(vtimezone_zone([], [eastern_dst])).toBe(`${VTZ_PREFIX}F${-4 * 3600}`);
    const fixed = `${VTZ_PREFIX}F${-5 * 3600}`;
    for (const rrule of ["", "FREQ=MONTHLY;BYMONTH=3;BYDAY=2SU", "FREQ=YEARLY;BYMONTH=3;BYDAY=XSU", "FREQ=YEARLY;BYMONTH=13;BYDAY=2SU", "FREQ=YEARLY;BYMONTH=3;BYDAY=2XX", "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU;COUNT=3"]) {
      expect(vtimezone_zone([eastern_std], [{ ...eastern_dst, rrule }])).toBe(fixed);
    }
  });
});

describe("vtz_offset", () => {
  it("is zero for a key it cannot read", () => {
    for (const key of ["Europe/Berlin", `${VTZ_PREFIX}Fnope`, `${VTZ_PREFIX}X1`, `${VTZ_PREFIX}R1|2`]) {
      expect(vtz_offset(0, key)).toBe(0);
    }
  });
});
