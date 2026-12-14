export function display(value: number): string {
  if (value === 0) return "0";
  const [digits, exponent] = value.toPrecision(12).split("e");
  const trimmed = digits.includes(".")
    ? digits.replace(/0+$/, "").replace(/\.$/, "")
    : digits;
  return exponent === undefined ? trimmed : trimmed + "e" + exponent;
}

export function selectionFor(
  text: string,
  offset: number,
): [number, number] | undefined {
  let bytes = 0,
    units = 0;
  const encoder = new TextEncoder();
  for (const ch of text) {
    if (bytes === offset) return [units, units + ch.length];
    bytes += encoder.encode(ch).length;
    units += ch.length;
  }
  if (bytes === offset) return [units, units];
}

export type Edit = { text: string; caret: number };
export function insert(
  text: string,
  start: number,
  end: number,
  input: string,
  answer: number | undefined,
  paste = false,
): Edit | undefined {
  if (input.includes("=")) return;
  const operator = /^[+*/^%-]$/.test(input);
  if (answer !== undefined) {
    if (!paste && input === "√") {
      const rooted = `√(${answer})`;
      return { text: rooted, caret: rooted.length };
    }
    if (!paste && operator) {
      const operand = answer < 0 ? "(" + String(answer) + ")" : String(answer);
      return { text: operand + input, caret: operand.length + 1 };
    }
    if (paste || /^[0-9().]$/.test(input) || input.startsWith("s")) {
      text = "";
      start = 0;
      end = 0;
    }
  }
  const prefix = text.slice(0, start);
  if (!paste && (operator || (input === "√" && start === end)) && prefix.endsWith(input)) return;
  const before = prefix.trimEnd();
  const operandStart = before === "" || /[+*/(^√-]$/.test(before);
  if (!paste && input === "." && operandStart && !/[0-9][eE][+-]$/.test(before))
    input = "0.";
  return {
    text: prefix + input + text.slice(end),
    caret: prefix.length + input.length,
  };
}
