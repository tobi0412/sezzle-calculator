import { afterEach, expect, it, vi } from "vitest";
import { calculate } from "./api";
afterEach(() => vi.unstubAllGlobals());
async function respond(
  status: number,
  body: string,
  media = "application/json",
) {
  const transport = vi
    .fn()
    .mockResolvedValue(
      new Response(body, { status, headers: { "Content-Type": media } }),
    );
  vi.stubGlobal("fetch", transport);
  const signal = new AbortController().signal;
  const outcome = await calculate(" 1+2 ", signal);
  expect(transport).toHaveBeenCalledWith("/api/calculations", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: '{"expression":" 1+2 "}',
    signal,
  });
  return outcome;
}
it("preserves successes, error details, position zero and compatible additions", async () => {
  expect(
    await respond(200, '{"result":0.30000000000000004,"extra":true}'),
  ).toEqual({ kind: "success", result: 0.30000000000000004 });
  for (const [code, pos] of [
    ["INVALID_EXPRESSION", 0],
    ["MATH_ERROR", undefined],
    ["FUTURE_CODE", undefined],
  ] as const)
    expect(
      await respond(
        422,
        JSON.stringify({
          error: { code, message: "Details", position: 0, future: true },
        }),
      ),
    ).toEqual({
      kind: "rejection",
      status: 422,
      code,
      message: "Details",
      position: pos,
    });
});
it("classifies malformed responses and status mismatches", async () => {
  for (const [status, body] of [
    [200, "{"],
    [200, "null"],
    [200, '{"result":"1"}'],
    [200, '{"result":1e400}'],
    [201, '{"result":1}'],
    [400, '{"error":{"code":"DIVISION_BY_ZERO","message":"No"}}'],
    [400, '{"error":{"code":"MATH_ERROR","message":"Invalid argument"}}'],
    [422, '{"error":{}}'],
  ] as const)
    expect(await respond(status, body)).toEqual({ kind: "invalid" });
  expect(await respond(200, "{}", "text/html")).toEqual({ kind: "invalid" });
});
it("keeps cancellation distinct from network failure", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
  const ac = new AbortController();
  expect(await calculate("1", ac.signal)).toEqual({ kind: "network" });
  ac.abort();
  expect(await calculate("1", ac.signal)).toEqual({ kind: "cancelled" });
});
