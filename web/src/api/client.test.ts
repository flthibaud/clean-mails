import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, apiFetch, CSRF_HEADER } from "./client";

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json; charset=utf-8" },
    }),
  );
  vi.stubGlobal("fetch", fn);
  return fn;
}

afterEach(() => vi.unstubAllGlobals());

describe("apiFetch", () => {
  it("sends the CSRF header and returns the JSON body", async () => {
    const fetchMock = mockFetch(200, { status: "ok" });

    await expect(apiFetch("/api/health")).resolves.toEqual({ status: "ok" });

    const init = fetchMock.mock.calls[0]![1] as RequestInit;
    expect(new Headers(init.headers).get(CSRF_HEADER)).toBe("clean-mails");
  });

  it("throws an ApiError with the server message", async () => {
    mockFetch(403, { error: "origin not allowed" });

    const err = await apiFetch("/api/x", { method: "POST" }).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 403, message: "origin not allowed" });
  });
});
