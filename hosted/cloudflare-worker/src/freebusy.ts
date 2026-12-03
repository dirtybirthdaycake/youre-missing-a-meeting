import { type Meeting, type Settings, ShowAs } from "./settings";

/** is_free_busy_only: every meeting is an anonymous placeholder block. */
export function is_free_busy_only(meetings: Meeting[]): boolean {
  if (meetings.length === 0) {
    return false;
  }
  return meetings.every((m) => m.placeholder);
}

function is_away(s: ShowAs): boolean {
  return s === ShowAs.OOF || s === ShowAs.WorkingElsewhere;
}

export function show_as_name(s: ShowAs): string {
  switch (s) {
    case ShowAs.Free:
      return "Free";
    case ShowAs.Tentative:
      return "Tentative";
    case ShowAs.OOF:
      return "Out of office";
    case ShowAs.WorkingElsewhere:
      return "Working elsewhere";
    default:
      return "Busy";
  }
}

/**
 * apply_free_busy turns a free/busy-only feed's meetings into named blocks
 * ("Busy block on Work") whose identity is their slot, and drops away
 * blocks unless asked to keep them. Other feeds come back unchanged.
 */
export function apply_free_busy(meetings: Meeting[], s: Settings, cal_idx: number): Meeting[] {
  if (s.free_busy === "off") {
    return meetings;
  }
  if (s.free_busy === "auto" && !is_free_busy_only(meetings)) {
    return meetings;
  }
  let name = s.calendar_name;
  if (name === "") {
    name = `Calendar ${cal_idx + 1}`;
  }
  const out: Meeting[] = [];
  for (const m of meetings) {
    if (is_away(m.show_as) && !s.free_busy_include_away) {
      continue;
    }
    out.push({
      ...m,
      free_busy: true,
      uid: `freebusy-${cal_idx}-${Math.floor(m.start / 1000)}-${Math.floor(m.end / 1000)}`,
      occurrence: "",
      summary: `${show_as_name(m.show_as)} block on ${name}`,
    });
  }
  return out;
}
