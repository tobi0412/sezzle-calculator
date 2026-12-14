import { afterEach, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { Calculator } from "./Calculator";
import type { Outcome } from "./api";
afterEach(cleanup);

it("submits visible advanced operators from keypad and keyboard", async () => {
  const { calls, field, button, change, key, finish } = setup();
  change("5+4");
  key("Enter");
  await finish(0, { kind: "success", result: 9 });
  key("√");
  expect(field).toHaveProperty("value", "√(9)");
  fireEvent.click(button("Power"));
  key("2");
  fireEvent.click(button("Percent"));
  key("%");
  expect(field).toHaveProperty("value", "√(9)^2%");
  expect(calls).toHaveLength(1);
  key("Enter");
  expect(calls[1].text).toBe("√(9)^2%");
});

it("exits continuation on a modified navigation key", async () => {
  const { field, button, change, key, finish } = setup();
  change("5+4");
  key("Enter");
  await finish(0, { kind: "success", result: 9 });
  fireEvent.keyDown(field, { key: "ArrowLeft", metaKey: true });
  field.setSelectionRange(0, 0);
  fireEvent.click(button("Square root"));
  expect(field.value).toBe("√5+4");
});

it("places the caret after a lone radical for an end-of-input error", async () => {
  const { field, button, key, finish } = setup();
  fireEvent.click(button("Square root"));
  key("Enter");
  field.setSelectionRange(0, 0);
  await finish(0, { kind: "rejection", status: 422, code: "INVALID_EXPRESSION", message: "Expected an operand.", position: 3 });
  expect(field).toHaveProperty("selectionStart", 1);
  expect(field).toHaveProperty("selectionEnd", 1);
});
function setup() {
  const calls: {
    text: string;
    signal: AbortSignal;
    resolve: (v: Outcome) => void;
  }[] = [];
  const request = vi.fn(
    (text: string, signal: AbortSignal) =>
      new Promise<Outcome>((resolve) => calls.push({ text, signal, resolve })),
  );
  render(<Calculator request={request} />);
  const field = screen.getByRole<HTMLTextAreaElement>("textbox");
  const button = (name: string) => screen.getByRole("button", { name });
  const change = (text: string) =>
    fireEvent.change(field, { target: { value: text } });
  const key = (key: string) => fireEvent.keyDown(field, { key });
  const finish = async (i: number, outcome: Outcome) =>
    act(async () => calls[i].resolve(outcome));
  return { calls, field, button, change, key, finish };
}
it("ignores pending duplicates, clears stale loading, and discards obsolete outcomes across undo and newer requests", async () => {
  const { calls, button, change, key, finish } = setup();
  change("1+2");
  key("Enter");
  key("=");
  expect(calls).toHaveLength(1);
  expect(button("=")).toHaveProperty("disabled", true);
  change("3*4");
  change("1+2");
  expect(calls[0].signal.aborted).toBe(true);
  expect(button("=")).toHaveProperty("disabled", false);
  key("=");
  await finish(0, { kind: "success", result: 99 });
  expect(button("=")).toHaveProperty("disabled", true);
  await finish(1, { kind: "success", result: 3 });
  expect(screen.getByText("3", { selector: "output" })).toBeTruthy();
  key("Enter");
  change("5");
  key("Enter");
  await finish(3, { kind: "success", result: 5 });
  await finish(2, {
    kind: "rejection",
    code: "INVALID_EXPRESSION",
    message: "Stale",
    status: 422,
    position: 0,
  });
  expect(screen.queryByText("Stale")).toBeNull();
  expect(calls.map((x) => x.text)).toEqual(["1+2", "1+2", "1+2", "5"]);
});
it("starts a fresh decimal and preserves text and selection during explicit editing", async () => {
  const { calls, field, button, change, key, finish } = setup();
  change("2+3");
  fireEvent.click(button("="));
  await finish(0, { kind: "success", result: 5 });
  fireEvent.click(button("."));
  expect(field).toHaveProperty("value", "0.");
  key("5");
  key("=");
  expect(calls[1].text).toBe("0.5");
  await finish(1, { kind: "success", result: 0.5 });
  fireEvent.pointerDown(field);
  key("+");
  expect(field).toHaveProperty("value", "0.5+");
  fireEvent.click(button("Clear"));
  expect(field).toHaveProperty("value", "");
});
