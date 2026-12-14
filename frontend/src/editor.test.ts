import { describe, it, expect } from "vitest";
import { display, insert, selectionFor } from "./editor";
describe("display", () => {
  it.each([
    [0, "0"],
    [1 / 3, "0.333333333333"],
    [1e-6, "0.000001"],
    [1e-7, "1e-7"],
    [999999999999.75, "1e+12"],
    [9.999999999999e-7, "0.000001"],
    [-123456789012.5, "-123456789013"],
    [123456789012.5, "123456789013"],
    [123456789012.49998, "123456789012"],
    [1000, "1000"],
    [Number.MAX_VALUE, "1.79769313486e+308"],
  ])("%s displays as %s", (v, s) => expect(display(Number(v))).toBe(s));
});
it("maps UTF-8 offsets to whole UTF-16 characters and end carets", () => {
  for (const [p, want] of [
    [0, [0, 1]],
    [3, [2, 4]],
    [7, [4, 4]],
    [4, undefined],
    [8, undefined],
    [-1, undefined],
    [1.5, undefined],
  ] as const)
    expect(selectionFor("é+💥", p)).toEqual(want);
  expect(selectionFor("", 0)).toEqual([0, 0]);
});
it("uses the retained value for continuation and treats paste as a single edit", () => {
  expect(insert("1/3", 3, 3, "*", 1 / 3)?.text).toBe("0.3333333333333333*");
  expect(insert("2-5", 3, 3, "-", -3)?.text).toBe("(-3)-");
  expect(insert("0", 1, 1, "+", 0)?.text).toBe("0+");
  for (const fresh of ["7", "(", ".", "2--3", "-"])
    expect(
      insert("2+2", 3, 3, fresh, 4, ["-", "2--3"].includes(fresh))?.text,
    ).toBe(fresh === "." ? "0." : fresh);
  expect(insert("1", 0, 1, "2=", 1, true)).toBeUndefined();
  expect(insert("3-", 2, 2, "-", undefined)).toBeUndefined();
});
it("inserts a visible leading zero only at operand start", () => {
  for (const prefix of ["", "2*", "-", "( ", "2 + ", "2^", "√"])
    expect(
      insert(prefix, prefix.length, prefix.length, ".", undefined)?.text,
    ).toBe(prefix + "0.");
  expect(insert("12", 2, 2, ".", undefined)?.text).toBe("12.");
  expect(insert("1e-", 3, 3, ".", undefined)?.text).toBe("1e-.");
  expect(insert("2*4", 2, 3, ".", undefined)).toEqual({
    text: "2*0.",
    caret: 4,
  });
  expect(insert("", 0, 0, ".5", undefined, true)?.text).toBe(".5");
});

it("continues with advanced keys using the lossless operand", () => {
  expect(insert("1/3", 3, 3, "√", 1 / 3)?.text).toBe("√(0.3333333333333333)");
  expect(insert("1-3", 3, 3, "^", -2)?.text).toBe("(-2)^");
  expect(insert("1-3", 3, 3, "%", -2)?.text).toBe("(-2)%");
  expect(insert("1-3", 3, 3, "√", -2)?.text).toBe("√(-2)");
  expect(insert("9", 1, 1, "s", 9)?.text).toBe("s");
  expect(insert("9", 1, 1, "√", 9, true)?.text).toBe("√");
  expect(insert("√(16)", 1, 5, "√", undefined)).toEqual({ text: "√√", caret: 2 });
  expect(insert("10%", 3, 3, "%", undefined)).toBeUndefined();
  expect(insert("10%", 3, 3, "%", undefined, true)?.text).toBe("10%%");
});
