import type { Webhook } from "./settings";

export type Fetcher = (input: string, init?: RequestInit) => Promise<Response>;

/**
 * ntfy_request: ntfy only reads a JSON body posted to the server root with
 * the topic inside it, but people configure the topic URL. Split it, as
 * ntfyRequest in client.go does.
 */
export function ntfy_request(topic_url: string, body: string): { url: string; body: string } {
  const u = new URL(topic_url);
  const path = u.pathname.replace(/\/+$/, "");
  const cut = path.lastIndexOf("/");
  const topic = path.slice(cut + 1);
  if (topic === "") {
    throw new Error("ntfy URL must end with the topic name, e.g. https://ntfy.sh/my-topic");
  }
  const payload = JSON.parse(body) as Record<string, unknown>;
  payload.topic = topic;
  u.pathname = path.slice(0, cut + 1);
  return { url: u.toString(), body: JSON.stringify(payload) };
}

/** send posts one body to one webhook and throws on failure. */
export async function send(fetcher: Fetcher, wh: Webhook, body: string): Promise<void> {
  let url = wh.url;
  let payload = body;
  if (wh.format === "ntfy") {
    const r = ntfy_request(wh.url, body);
    url = r.url;
    payload = r.body;
  }
  const resp = await fetcher(url, {
    method: "POST",
    headers: { "Content-Type": "application/json", "User-Agent": "ymm-cloudflare-worker" },
    body: payload,
    signal: AbortSignal.timeout(10_000),
    // A followed 301, 302 or 303 turns the POST into a GET with no body,
    // which a server can answer 200: the reminder would count as sent and
    // never arrive. A redirect is reported instead.
    redirect: "manual",
  });
  // Nothing reads the answer; leaving it open holds one of the Worker's
  // few simultaneous connections.
  await resp.body?.cancel();
  if (resp.status >= 300 && resp.status < 400) {
    throw new Error(`webhook answered ${resp.status}, a redirect: set the webhook to the address it redirects to`);
  }
  if (!resp.ok) {
    throw new Error(`webhook answered ${resp.status}`);
  }
}
