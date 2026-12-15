import { describe, expect, it } from "vitest";
import { ntfy_request, send } from "../src/send";

describe("ntfy_request", () => {
  it("posts to the server root with the topic inside", () => {
    expect(ntfy_request("https://ntfy.sh/my-topic/", '{"title":"t"}')).toEqual({
      url: "https://ntfy.sh/",
      body: '{"title":"t","topic":"my-topic"}',
    });
    expect(ntfy_request("https://n.example/sub/alerts", "{}").url).toBe("https://n.example/sub/");
  });

  it("needs a topic", () => {
    expect(() => ntfy_request("https://ntfy.sh/", "{}")).toThrow(/topic/);
  });
});

describe("send", () => {
  it("posts JSON and fails on errors", async () => {
    const calls: { url: string; init?: RequestInit }[] = [];
    const ok = async (url: string, init?: RequestInit) => {
      calls.push({ url, init });
      return new Response("", { status: 200 });
    };
    await send(ok, { url: "https://hooks.example/x", format: "slack" }, '{"text":"hi"}');
    expect(calls[0]?.url).toBe("https://hooks.example/x");
    expect(calls[0]?.init?.method).toBe("POST");
    await send(ok, { url: "https://ntfy.sh/t", format: "ntfy" }, "{}");
    expect(calls[1]?.url).toBe("https://ntfy.sh/");
    expect(calls[1]?.init?.body).toBe('{"topic":"t"}');

    const bad = async () => new Response("", { status: 500 });
    await expect(send(bad, { url: "https://x", format: "json" }, "{}")).rejects.toThrow(/500/);
  });

  // Following a 301/302/303 would resend the POST as a bodiless GET, and a
  // 200 for that would count the reminder as delivered.
  it("does not follow a redirect", async () => {
    let init: RequestInit | undefined;
    const moved = async (_url: string, i?: RequestInit) => {
      init = i;
      return new Response(null, { status: 301, headers: { Location: "https://ntfy.example/t" } });
    };
    await expect(send(moved, { url: "http://ntfy.example/t", format: "ntfy" }, "{}")).rejects.toThrow(/301, a redirect/);
    expect(init?.redirect).toBe("manual");
  });
});
