import { useRef, useState } from "react";
import { MAX_SCORE, MIN_SCORE } from "../../../../entities/journal/model/types";

// Поле оценки. Компонент пересоздаётся (через key), когда сохранённое значение
// меняется, поэтому локальный текст всегда начинается с актуальной оценки.
export function GradeCell({
  value,
  label,
  onCommit,
}: {
  value: number | undefined;
  label: string;
  onCommit: (score: number | null) => Promise<boolean>;
}) {
  const initial = value === undefined ? "" : String(value);
  const [text, setText] = useState(initial);
  const [invalid, setInvalid] = useState(false);
  // Escape отменяет ввод: blur срабатывает раньше перерисовки, поэтому нужен флаг, а не state.
  const cancelled = useRef(false);

  const commit = async () => {
    if (cancelled.current) {
      cancelled.current = false;
      setText(initial);
      setInvalid(false);
      return;
    }
    const trimmed = text.trim();
    if (trimmed === initial) {
      setText(initial);
      setInvalid(false);
      return;
    }
    const next =
      trimmed === "" ? null : /^\d{1,3}$/.test(trimmed) ? Number(trimmed) : NaN;
    if (
      next !== null &&
      (Number.isNaN(next) || next < MIN_SCORE || next > MAX_SCORE)
    ) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    if (!(await onCommit(next))) setText(initial);
  };

  return (
    <input
      aria-invalid={invalid}
      aria-label={label}
      className={`w-14 rounded-md border px-1 py-1.5 text-center text-body-sm tabular-nums outline-none focus:border-brand-500 ${invalid ? "border-red-400 bg-red-50" : "border-(--color-border)"}`}
      inputMode="numeric"
      placeholder="—"
      title={
        invalid
          ? `Введите целое число от ${MIN_SCORE} до ${MAX_SCORE}`
          : undefined
      }
      value={text}
      onBlur={() => void commit()}
      onChange={(event) => {
        setText(event.target.value);
        setInvalid(false);
      }}
      onKeyDown={(event) => {
        if (event.key === "Enter") event.currentTarget.blur();
        if (event.key === "Escape") {
          cancelled.current = true;
          event.currentTarget.blur();
        }
      }}
    />
  );
}
