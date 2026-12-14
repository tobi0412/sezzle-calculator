import { test, expect } from "@playwright/test";
test.beforeEach(async ({ page }) => {
  await page.goto("/");
});

test("committed IME operators continue from the answer once", async ({ page }) => {
  const ime = await page.context().newCDPSession(page);
  const input = page.getByRole("textbox");
  for (const [operator, expected] of [["√", "√(9)"], ["^", "9^"]]) {
    await input.fill("5+4");
    await input.press("Enter");
    await expect(page.locator("output")).toHaveText("9");
    await ime.send("Input.imeSetComposition", { text: "x", selectionStart: 1, selectionEnd: 1 });
    await ime.send("Input.insertText", { text: operator });
    await expect(input).toHaveValue(expected);
  }
});

test("mobile keypad applies a percentage adjustment and takes the root of the result", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 });
  const press = (name: string) => page.getByRole("button", { name, exact: true }).click();
  for (const key of ["2", "0", "0", "+", "1", "0", "Percent", "="]) await press(key);
  await expect(page.locator("output")).toHaveText("220");
  await press("Square root");
  await expect(page.getByRole("textbox")).toHaveValue("√(220)");
  await expect(page.locator("output")).toHaveText("—");
  await press("=");
  await expect(page.locator("output")).toHaveText("14.8323969742");
});
test("a compound expression and repeated equals use the visible input", async ({
  page,
}) => {
  const input = page.getByRole("textbox");
  await input.pressSequentially("2+3*4");
  await input.press("Enter");
  await expect(page.locator("output")).toHaveText("14");
  const next = page.waitForRequest((r) =>
    r.url().endsWith("/api/calculations"),
  );
  await input.press("=");
  expect((await next).postDataJSON()).toEqual({ expression: "2+3*4" });
});
test("correct a highlighted error", async ({ page }) => {
  const input = page.getByRole("textbox");
  await input.fill("2 + * 3");
  await input.press("Enter");
  await expect(page.locator("output")).toContainText("Expected");
  expect(
    await input.evaluate(
      (el) =>
        el instanceof HTMLTextAreaElement &&
        el.value.slice(el.selectionStart, el.selectionEnd),
    ),
  ).toBe("*");
  await input.press("Backspace");
  await input.press("Enter");
  await expect(page.locator("output")).toHaveText("5");
});
test("mobile keypad continues from the full precision result", async ({
  page,
}) => {
  await page.setViewportSize({ width: 375, height: 700 });
  const press = (name: string) =>
    page.getByRole("button", { name, exact: true }).click();
  for (const k of ["1", "/", "3", "="]) await press(k);
  await expect(page.locator("output")).toHaveText("0.333333333333");
  await press("*");
  await expect(page.getByRole("textbox")).toHaveValue("0.3333333333333333*");
  await press("3");
  await press("=");
  await expect(page.locator("output")).toHaveText("1");
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
});
