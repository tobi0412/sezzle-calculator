export type Outcome =
  | { kind: "success"; result: number }
  | {
      kind: "rejection";
      status: number;
      code: string;
      message: string;
      position?: number;
    }
  | { kind: "network" | "invalid" | "cancelled" };

const statuses = new Map<string, number>([
  ["INVALID_REQUEST", 400],
  ["NOT_FOUND", 404],
  ["METHOD_NOT_ALLOWED", 405],
  ["REQUEST_TOO_LARGE", 413],
  ["UNSUPPORTED_MEDIA_TYPE", 415],
  ["INTERNAL_ERROR", 500],
  ...[
    "INVALID_EXPRESSION",
    "EXPRESSION_TOO_LONG",
    "EXPRESSION_TOO_DEEP",
    "DIVISION_BY_ZERO",
    "NUMERIC_OUT_OF_RANGE",
    "MATH_ERROR",
  ].map((code): [string, number] => [code, 422]),
]);
export async function calculate(
  expression: string,
  signal: AbortSignal,
): Promise<Outcome> {
  let response: Response;
  let body: string;
  try {
    response = await fetch("/api/calculations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ expression }),
      signal,
    });
    body = await response.text();
  } catch {
    return { kind: signal.aborted ? "cancelled" : "network" };
  }
  if (signal.aborted) return { kind: "cancelled" };
  if (
    response.headers.get("content-type")?.split(";")[0].trim().toLowerCase() !==
    "application/json"
  )
    return { kind: "invalid" };
  let value: unknown;
  try {
    value = JSON.parse(body);
  } catch {
    return { kind: "invalid" };
  }
  if (typeof value !== "object" || value === null) return { kind: "invalid" };
  if (
    response.status === 200 &&
    "result" in value &&
    typeof value.result === "number" &&
    Number.isFinite(value.result)
  )
    return { kind: "success", result: value.result };
  if (response.status < 400 || response.status > 599 || !("error" in value))
    return { kind: "invalid" };
  const error = value.error;
  if (
    typeof error !== "object" ||
    error === null ||
    !("code" in error) ||
    typeof error.code !== "string" ||
    !error.code ||
    !("message" in error) ||
    typeof error.message !== "string" ||
    !error.message
  )
    return { kind: "invalid" };
  const status = statuses.get(error.code);
  if (status !== undefined && response.status !== status)
    return { kind: "invalid" };
  const position =
    error.code === "INVALID_EXPRESSION" &&
    "position" in error &&
    typeof error.position === "number" &&
    Number.isInteger(error.position) &&
    error.position >= 0
      ? error.position
      : undefined;
  return {
    kind: "rejection",
    status: response.status,
    code: error.code,
    message: error.message,
    position,
  };
}
