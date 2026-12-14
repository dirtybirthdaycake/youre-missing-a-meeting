import { type Change, change_text } from "./changes";
import { type Reminder, reminder_body, reminder_title, time_range } from "./schedule";
import type { WebhookFormat } from "./settings";
import { clock, minutes_until, rfc3339 } from "./time";

const change_title = "Calendar change";

/**
 * discord_body: meeting titles come from whoever sent the invitation, so a
 * title like "@everyone" or "<@&role>" must not ping anyone. allowed_mentions
 * with no parse types keeps every mention as plain text.
 */
function discord_body(text: string): string {
  // Discord renders [text](url) as a link showing only its text; a title
  // such as "[Join](https://evil.example)" would disguise a link. A
  // zero-width space between "]" and "(" keeps it plain, as in format.go.
  return JSON.stringify({ content: text.replaceAll("](", "]\u200b("), allowed_mentions: { parse: [] } });
}

/**
 * slack_body escapes the three characters Slack reads as control sequences,
 * so a title cannot ping a channel (<!channel>) or show a link under other
 * text (<https://evil.example|Join>).
 */
function slack_body(text: string): string {
  return JSON.stringify({ text: text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;") });
}

function build_message(r: Reminder, now: number, tz: string): string {
  const m = r.meeting;
  if (m.free_busy) {
    return `${reminder_title(r, now)} (${time_range(m, tz)})`;
  }
  let msg = `${reminder_title(r, now)}: **${m.summary}** at ${clock(m.start, tz)}`;
  if (m.join_url !== "") {
    msg += `\n${m.join_url}`;
  } else if (m.location !== "") {
    msg += `\n📍 ${m.location}`;
  }
  return msg;
}

/** format_reminder builds the same bodies as webhook/format.go. */
export function format_reminder(format: WebhookFormat, r: Reminder, now: number, tz: string): string {
  switch (format) {
    case "discord":
      return discord_body(build_message(r, now, tz));
    case "slack":
      return slack_body(build_message(r, now, tz));
    case "ntfy":
      return JSON.stringify({
        title: reminder_title(r, now),
        message: reminder_body(r, tz),
        priority: 4,
        tags: ["calendar"],
      });
    default: {
      const m = r.meeting;
      return JSON.stringify({
        kind: "reminder",
        summary: m.summary,
        start: rfc3339(m.start, tz),
        end: rfc3339(m.end, tz),
        location: m.location,
        join_url: m.join_url,
        organizer: m.organizer,
        minutes_before: r.minutes_before,
        minutes_until_start: minutes_until(m.start, now),
        free_busy: m.free_busy,
      });
    }
  }
}

/** format_change builds a change alert; JSON bodies say "kind": "change". */
export function format_change(format: WebhookFormat, c: Change, now: number, tz: string): string {
  const message = change_text(c, now, tz);
  switch (format) {
    case "discord":
      return discord_body(message);
    case "slack":
      return slack_body(message);
    case "ntfy":
      return JSON.stringify({ title: change_title, message, priority: 4, tags: ["calendar"] });
  }
  const body: Record<string, unknown> = {
    kind: "change",
    change: c.kind,
    message,
    summary: c.summary,
    start: rfc3339(c.start, tz),
    end: rfc3339(c.end, tz),
    occurrences: c.count,
    free_busy: c.free_busy,
  };
  if (c.kind === "moved") {
    body.previous_start = rfc3339(c.prev_start, tz);
    body.previous_end = rfc3339(c.prev_end, tz);
  }
  if (c.kind === "renamed") {
    body.previous_summary = c.prev_summary;
  }
  if (c.kind === "location_changed") {
    body.location = c.location;
  }
  return JSON.stringify(body);
}
