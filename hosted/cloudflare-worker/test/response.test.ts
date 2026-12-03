import { describe, expect, it } from "vitest";
import { mail_address, parse_feed, parse_partstat } from "../src/parse";
import { is_remindable, pending_reminders } from "../src/schedule";
import { type Meeting, Response, ShowAs } from "../src/settings";
import { MINUTE, fixture, ics, meeting, settings, vevent } from "./helpers";

// The fixtures are in 2030, as in the Go tests.
const window = { timezone: "UTC", from: Date.UTC(2029, 11, 31), until: Date.UTC(2030, 0, 3) };

function by_uid(name: string): Map<string, Meeting> {
  return new Map(parse_feed(fixture(name), window).map((m) => [m.uid, m]));
}

function remindable(name: string): string[] {
  const s = settings();
  return parse_feed(fixture(name), window)
    .filter((m) => is_remindable(m, s))
    .map((m) => m.uid)
    .sort();
}

describe("owner response, as TestParse_OwnerResponse in Go", () => {
  it("reads the owner's PARTSTAT from invites_google.ics", () => {
    const got = by_uid("invites_google.ics");
    const want: Record<string, Response> = {
      "accepted@test": Response.Accepted,
      "pending@test": Response.NeedsAction,
      "maybe@test": Response.Tentative,
      "declined@test": Response.Declined,
      "mine@test": Response.Accepted,
      "nopartstat@test": Response.NeedsAction,
      "solo@test": Response.Unknown,
    };
    for (const [uid, r] of Object.entries(want)) {
      expect(got.get(uid)?.response, uid).toBe(r);
    }
  });

  it("treats an Outlook tentative invitation as tentative, not free", () => {
    const got = by_uid("invites_outlook.ics");
    expect(got.get("outlook-pending@test")).toMatchObject({ show_as: ShowAs.Tentative, response: Response.Unknown });
    expect(got.get("outlook-busy@test")).toMatchObject({ show_as: ShowAs.Busy, response: Response.Unknown });
  });

  it("knows no owner when the feed is not named after an address", () => {
    const feed = ics([
      "X-WR-CALNAME:Work",
      vevent(["UID:a", "DTSTART:20300101T100000Z", "ATTENDEE;PARTSTAT=DECLINED:mailto:work"]),
    ]);
    expect(parse_feed(feed, window)[0]?.response).toBe(Response.Unknown);
  });

  it("ignores X-WR-CALNAME inside a nested component", () => {
    const feed = ics([
      "BEGIN:VTIMEZONE",
      "X-WR-CALNAME:me@example.com",
      "END:VTIMEZONE",
      vevent(["UID:a", "DTSTART:20300101T100000Z", "ATTENDEE;PARTSTAT=DECLINED:mailto:me@example.com"]),
    ]);
    expect(parse_feed(feed, window)[0]?.response).toBe(Response.Unknown);
  });

  it("reads quoted and unknown PARTSTATs and mailto addresses", () => {
    expect(parse_partstat('"DECLINED"')).toBe(Response.Declined);
    expect(parse_partstat("delegated")).toBe(Response.Unknown);
    expect(mail_address(" MAILTO:Me@Example.com ")).toBe("me@example.com");
  });
});

describe("remindable set matches the desktop app", () => {
  // Desktop IsRemindable with SkipFree on and OnlyAccepted off (the defaults).
  it("invites_google.ics skips only the declined meeting", () => {
    expect(remindable("invites_google.ics")).toEqual(
      ["accepted@test", "maybe@test", "mine@test", "nopartstat@test", "pending@test", "solo@test"].sort(),
    );
  });

  it("invites_outlook.ics keeps both meetings", () => {
    expect(remindable("invites_outlook.ics")).toEqual(["outlook-busy@test", "outlook-pending@test"]);
  });

  it("follows IsRemindable's response rules", () => {
    const s = settings();
    const cases: [Response, ShowAs, boolean][] = [
      [Response.Accepted, ShowAs.Busy, true],
      [Response.NeedsAction, ShowAs.Busy, true],
      [Response.NeedsAction, ShowAs.Free, true],
      [Response.Tentative, ShowAs.Free, true],
      [Response.Declined, ShowAs.Busy, false],
      [Response.Unknown, ShowAs.Busy, true],
      [Response.Unknown, ShowAs.Tentative, true],
      [Response.Accepted, ShowAs.Free, false],
      [Response.Unknown, ShowAs.Free, false],
    ];
    for (const [response, show_as, want] of cases) {
      expect(is_remindable(meeting({ response, show_as }), s), `${response}/${show_as}`).toBe(want);
    }
  });

  it("sends no reminder for a declined meeting", () => {
    const declined = meeting({ response: Response.Declined });
    const keep = settings({ SKIP_FREE: "false" });
    expect(pending_reminders([declined], declined.start - 4 * MINUTE, keep, () => false)).toEqual([]);
  });
});
