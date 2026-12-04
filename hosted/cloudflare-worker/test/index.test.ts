import { describe, expect, it, vi } from "vitest";
import worker from "../src/index";
import { make_env } from "./helpers";

describe("worker entry", () => {
  it("reports configuration without secrets", async () => {
    const env = make_env({ CALENDAR_URL: "https://secret.example/feed.ics", WEBHOOK_URL: "https://ntfy.sh/t" });
    const resp = await worker.fetch(new Request("https://w.example/"), env);
    const text = await resp.text();
    expect(JSON.parse(text)).toEqual({ ok: true, warnings: [], calendars: 1, webhooks: 1, reminder_minutes: [5], timezone: "UTC" });
    expect(text).not.toContain("secret");
  });

  it("reports settings fallbacks as warnings, never a URL", async () => {
    const env = make_env({
      CALENDAR_URL: "https://secret.example/feed.ics",
      WEBHOOK_URL: "https://secret.example/hook",
      TIMEZONE: "Mars/Olympus",
      WEBHOOK_FORMAT: "teams",
    });
    const text = await (await worker.fetch(new Request("https://w.example/"), env)).text();
    const body = JSON.parse(text);
    expect(body.warnings).toHaveLength(2);
    expect(body.warnings[0]).toContain("WEBHOOK_FORMAT");
    expect(body.warnings[1]).toContain("Mars/Olympus");
    expect(text).not.toContain("secret");
  });

  it("logs settings warnings on the cron", async () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    const errors = vi.spyOn(console, "error").mockImplementation(() => undefined);
    let pending: Promise<unknown> = Promise.resolve();
    const ctx = { waitUntil: (p: Promise<unknown>) => (pending = p) } as unknown as ExecutionContext;
    await worker.scheduled(
      { scheduledTime: Date.now(), cron: "* * * * *" } as ScheduledController,
      make_env({ TIMEZONE: "Nowhere/Land" }),
      ctx,
    );
    await pending;
    expect(warn).toHaveBeenCalledTimes(1);
    expect(warn).toHaveBeenCalledWith(expect.stringContaining("Nowhere/Land"));
    warn.mockRestore();
    errors.mockRestore();
  });

  it("counts webcal links without showing them", async () => {
    const env = make_env({
      CALENDAR_URL: "webcal://secret.example/a.ics webcals://secret.example/b.ics",
      WEBHOOK_URL: "https://ntfy.sh/t",
    });
    const text = await (await worker.fetch(new Request("https://w.example/"), env)).text();
    expect(JSON.parse(text)).toMatchObject({ ok: true, calendars: 2 });
    expect(text).not.toContain("secret");
  });

  it("runs on the cron and logs errors", async () => {
    const errors = vi.spyOn(console, "error").mockImplementation(() => undefined);
    let pending: Promise<unknown> = Promise.resolve();
    const ctx = { waitUntil: (p: Promise<unknown>) => (pending = p) } as unknown as ExecutionContext;
    await worker.scheduled({ scheduledTime: Date.now(), cron: "* * * * *" } as ScheduledController, make_env(), ctx);
    await pending;
    expect(errors).toHaveBeenCalledWith(expect.stringMatching(/CALENDAR_URL/));
    errors.mockRestore();
  });
});
