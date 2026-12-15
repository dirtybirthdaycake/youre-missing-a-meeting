import { readFileSync } from "node:fs";
import { join } from "node:path";
import { type Env, type Meeting, Response, ShowAs, load_settings, type Settings } from "../src/settings";

/** fixture reads a shared testdata/ file, the same ones the Go tests use. */
export function fixture(name: string): string {
  return readFileSync(join(__dirname, "..", "..", "..", "testdata", name), "utf8");
}

/** FakeKV is an in-memory KVNamespace with the calls the Worker uses. */
export class FakeKV {
  data = new Map<string, string>();
  puts = 0;
  /** put_keys lists every key written, in order. */
  put_keys: string[] = [];
  /** get_keys lists every key read, in order. */
  get_keys: string[] = [];
  async get(key: string, type?: "json"): Promise<unknown> {
    this.get_keys.push(key);
    const v = this.data.get(key);
    if (v === undefined) {
      return null;
    }
    if (type === "json") {
      return JSON.parse(v);
    }
    return v;
  }
  /** ttls holds the expirationTtl each key was last put with. */
  ttls = new Map<string, number | undefined>();
  async put(key: string, value: string, opts?: { expirationTtl?: number }): Promise<void> {
    this.puts++;
    this.put_keys.push(key);
    this.data.set(key, value);
    this.ttls.set(key, opts?.expirationTtl);
  }
  async delete(key: string): Promise<void> {
    this.data.delete(key);
  }
}

export function make_env(vars: Partial<Env> = {}): Env & { STATE: FakeKV } {
  return { STATE: new FakeKV() as unknown as KVNamespace, ...vars } as Env & { STATE: FakeKV };
}

export function settings(vars: Partial<Env> = {}): Settings {
  return load_settings(make_env(vars));
}

export const MINUTE = 60_000;
export const HOUR = 60 * MINUTE;
export const DAY = 24 * HOUR;

export function meeting(over: Partial<Meeting> = {}): Meeting {
  return {
    uid: "m1",
    summary: "Standup",
    start: Date.UTC(2026, 2, 2, 10, 0),
    end: Date.UTC(2026, 2, 2, 10, 30),
    location: "",
    join_url: "",
    organizer: "",
    show_as: ShowAs.Busy,
    response: Response.Unknown,
    all_day: false,
    free_busy: false,
    placeholder: false,
    occurrence: "",
    ...over,
  };
}

export function ics(events: string[]): string {
  return ["BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Test//Test//EN", ...events, "END:VCALENDAR", ""].join("\r\n");
}

export function vevent(lines: string[]): string {
  return ["BEGIN:VEVENT", ...lines, "END:VEVENT"].join("\r\n");
}
