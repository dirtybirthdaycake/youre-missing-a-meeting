import { run_once } from "./run";
import { type Env, load_settings } from "./settings";

export default {
  async scheduled(controller: ScheduledController, env: Env, ctx: ExecutionContext): Promise<void> {
    ctx.waitUntil(
      run_once(env, controller.scheduledTime, (input, init) => fetch(input, init)).then((r) => {
        for (const w of r.warnings) {
          console.warn(w);
        }
        for (const e of r.errors) {
          console.error(e);
        }
      }),
    );
  },

  // A status page that says whether the Worker is configured, without
  // revealing any feed, webhook or meeting.
  async fetch(_request: Request, env: Env): Promise<Response> {
    const s = load_settings(env);
    return Response.json({
      ok: s.feeds.length > 0 && s.webhooks.length > 0,
      warnings: s.warnings,
      calendars: s.feeds.length,
      webhooks: s.webhooks.length,
      reminder_minutes: s.reminder_minutes,
      timezone: s.timezone,
    });
  },
};
