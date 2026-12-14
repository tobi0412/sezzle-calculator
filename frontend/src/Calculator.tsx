import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { calculate } from "./api";
import { display, insert, selectionFor } from "./editor";

const keys = [
  "√",
  "^",
  "%",
  "⌫",
  "(",
  ")",
  "Clear",
  "/",
  "7",
  "8",
  "9",
  "*",
  "4",
  "5",
  "6",
  "-",
  "1",
  "2",
  "3",
  "+",
  "0",
  ".",
  "=",
];
const keyAppearance: Partial<
  Record<string, { variant: "operator" | "utility" | "equals"; symbol?: string; label?: string }>
> = {
  "^": { variant: "operator", label: "Power" },
  "√": { variant: "operator", label: "Square root" },
  "%": { variant: "operator", label: "Percent" },
  "*": { variant: "operator", symbol: "×" },
  "/": { variant: "operator", symbol: "÷" },
  "-": { variant: "operator", symbol: "−" },
  "+": { variant: "operator" },
  "(": { variant: "utility" },
  ")": { variant: "utility" },
  "⌫": { variant: "utility", label: "Backspace" },
  Clear: { variant: "utility" },
  "=": { variant: "equals" },
};
type Feedback =
  | { kind: "idle" | "pending" }
  | { kind: "success"; value: number }
  | { kind: "error"; message: string; invalidExpression: boolean };

export function Calculator({
  request = calculate,
}: {
  request?: typeof calculate;
}) {
  const [text, setText] = useState("");
  const [feedback, setFeedback] = useState<Feedback>({ kind: "idle" });
  const field = useRef<HTMLTextAreaElement>(null);
  const active = useRef<AbortController | null>(null);
  const retained = useRef<number | undefined>(undefined);
  const continuing = useRef(false);
  // An IME previews text in the field before committing the final characters.
  const composition = useRef<{
    text: string;
    start: number;
    end: number;
    answer?: number;
  } | null>(null);
  const selection = useRef<[number, number] | undefined>(undefined);
  useEffect(
    () => () => {
      const old = active.current;
      active.current = null;
      old?.abort();
    },
    [],
  );
  useLayoutEffect(() => {
    if (selection.current && field.current) {
      field.current.focus();
      field.current.setSelectionRange(...selection.current);
      selection.current = undefined;
    }
  });

  function update(next: string) {
    continuing.current = false;
    if (next === text) return;
    const old = active.current;
    active.current = null;
    old?.abort();
    setText(next);
    setFeedback({ kind: "idle" });
  }
  // Keep editor changes in the browser undo history, including keypad input.
  // Controlled state is also updated directly for browsers without insertText.
  const applyingEdit = useRef(false);
  function replaceText(next: string, caret: number) {
    const f = field.current;
    if (!f) return;
    f.focus();
    if (next !== text && typeof document.execCommand === "function") {
      let left = 0;
      while (
        left < next.length &&
        left < text.length &&
        next[left] === text[left]
      )
        left++;
      let oldEnd = text.length,
        newEnd = next.length;
      while (
        oldEnd > left &&
        newEnd > left &&
        text[oldEnd - 1] === next[newEnd - 1]
      ) {
        oldEnd--;
        newEnd--;
      }
      f.setSelectionRange(left, oldEnd);
      applyingEdit.current = true;
      try {
        const replacement = next.slice(left, newEnd);
        document.execCommand(
          replacement ? "insertText" : "delete",
          false,
          replacement,
        );
      } finally {
        applyingEdit.current = false;
      }
    }
    if (next === text) f.setSelectionRange(caret, caret);
    else selection.current = [caret, caret];
    update(next);
  }
  function edit(input: string, paste = false) {
    const f = field.current;
    if (!f) return;
    const change = insert(
      text,
      f.selectionStart,
      f.selectionEnd,
      input,
      continuing.current ? retained.current : undefined,
      paste,
    );
    if (!change) return;
    replaceText(change.text, change.caret);
  }
  async function submit() {
    if (active.current) return;
    const id = new AbortController();
    active.current = id;
    continuing.current = false;
    setFeedback({ kind: "pending" });
    const outcome = await request(text, id.signal);
    if (active.current !== id) return;
    active.current = null;
    if (outcome.kind === "success") {
      retained.current = outcome.result;
      continuing.current = true;
      setFeedback({ kind: "success", value: outcome.result });
    } else if (outcome.kind === "cancelled") setFeedback({ kind: "idle" });
    else {
      if (outcome.kind === "rejection" && outcome.position !== undefined)
        selection.current = selectionFor(text, outcome.position);
      const message =
        outcome.kind === "rejection"
          ? outcome.message
          : outcome.kind === "network"
            ? "Could not reach the calculator. Submit again to retry."
            : "The calculator returned an unreadable response.";
      setFeedback({
        kind: "error",
        message,
        invalidExpression:
          outcome.kind === "rejection" && outcome.status === 422,
      });
    }
  }
  function press(key: string) {
    if (key === "=") {
      void submit();
      return;
    }
    if (key === "Clear") {
      const old = active.current;
      active.current = null;
      old?.abort();
      retained.current = undefined;
      continuing.current = false;
      setText("");
      setFeedback({ kind: "idle" });
      field.current?.focus();
      return;
    }
    const f = field.current;
    if (key === "⌫" && f) {
      const end = f.selectionEnd,
        start = f.selectionStart;
      const previous =
        start === end
          ? start - (Array.from(text.slice(0, start)).at(-1)?.length ?? 0)
          : start;
      replaceText(text.slice(0, previous) + text.slice(end), previous);
      return;
    }
    edit(key);
  }
  const invalidExpression =
    feedback.kind === "error" && feedback.invalidExpression;

  return (
    <main className="calculator-layout">
      <header className="intro">
        <h1>Calculator</h1>
        <p>Type a calculation or use the keypad.</p>
      </header>
      <p className="keyboard-tip" id="keyboard-tip">
        Calculate with <kbd>Enter</kbd> or <kbd>=</kbd>.
      </p>
      <section className="panel" aria-label="Calculator">
        <div className="display">
          <label htmlFor="expression">Expression</label>
          <textarea
            id="expression"
            ref={field}
            value={text}
            aria-describedby={
              invalidExpression ? "readout-value keyboard-tip" : "keyboard-tip"
            }
            aria-invalid={invalidExpression || undefined}
            rows={2}
            spellCheck={false}
            autoCapitalize="off"
            onPointerDown={() => {
              continuing.current = false;
            }}
            onChange={(e) => {
              if (!applyingEdit.current) update(e.target.value);
            }}
            onCompositionStart={({ currentTarget }) => {
              composition.current = {
                text,
                start: currentTarget.selectionStart,
                end: currentTarget.selectionEnd,
                answer: continuing.current ? retained.current : undefined,
              };
            }}
            onCompositionEnd={({ data }) => {
              const original = composition.current;
              composition.current = null;
              if (!original) return;
              if (!data) {
                continuing.current = original.answer !== undefined;
                return;
              }
              const change = insert(
                original.text, original.start, original.end, data, original.answer,
              );
              replaceText(change?.text ?? original.text, change?.caret ?? original.start);
            }}
            onPaste={(e) => {
              e.preventDefault();
              edit(e.clipboardData.getData("text/plain"), true);
            }}
            onBeforeInput={(e) => {
              const input = e.data;
              if (
                !applyingEdit.current &&
                !composition.current &&
                input &&
                !(e.nativeEvent instanceof CompositionEvent)
              ) {
                e.preventDefault();
                if (input === "=") void submit();
                else edit(input);
              }
            }}
            onKeyDown={(e) => {
              if (e.nativeEvent.isComposing || e.keyCode === 229) return;
              if (e.key === "Enter" || e.key === "=") {
                e.preventDefault();
                void submit();
                return;
              }
              if (
                [
                  "ArrowLeft",
                  "ArrowRight",
                  "ArrowUp",
                  "ArrowDown",
                  "Home",
                  "End",
                  "Backspace",
                  "Delete",
                ].includes(e.key)
              )
                continuing.current = false;
              if (e.metaKey || e.ctrlKey) {
                if (e.key.toLowerCase() === "a") continuing.current = false;
                return;
              }
              if (e.key.length === 1 && !e.altKey) {
                e.preventDefault();
                edit(e.key);
              }
            }}
          />
          <div className="readout" data-state={feedback.kind}>
            <span id="readout-label">
              {feedback.kind === "error" ? "Error" : "Result"}
            </span>
            <output
              id="readout-value"
              htmlFor="expression"
              aria-labelledby="readout-label"
            >
              {feedback.kind === "success"
                ? display(feedback.value)
                : feedback.kind === "error"
                  ? feedback.message
                  : feedback.kind === "pending"
                    ? "Calculating…"
                    : "—"}
            </output>
          </div>
        </div>
        <div className="keys">
          {keys.map((key) => (
            <button
              key={key}
              type="button"
              disabled={key === "=" && feedback.kind === "pending"}
              aria-label={keyAppearance[key]?.label ?? key}
              data-key={key}
              className={keyAppearance[key]?.variant}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => press(key)}
            >
              {keyAppearance[key]?.symbol ?? key}
            </button>
          ))}
        </div>
      </section>
    </main>
  );
}
