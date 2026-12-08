import { useState } from "react";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";

export type ProjectDraft = { title: string; description: string };
type Size = "small" | "medium" | "large";

const sizes: { id: Size; label: string; hint: string }[] = [
  { id: "small", label: "Малый", hint: "≈ 1 неделя" },
  { id: "medium", label: "Средний", hint: "2–3 недели" },
  { id: "large", label: "Большой", hint: "4–6 недель" },
];

const fieldClass =
  "mt-1.5 w-full rounded-md border border-(--color-border) bg-white px-3 py-2.5 text-body-sm font-normal text-ink-900 outline-none focus:border-brand-500";

// ИИ-помощник: по теме, размеру проекта и лекции выбранного модуля предлагает черновик
// командного проекта. Результат подставляется в форму, преподаватель правит его сам.
export function AiAssistant({
  moduleId,
  hasContent,
  onDraft,
}: {
  moduleId: string;
  hasContent: boolean;
  onDraft: (draft: ProjectDraft) => void;
}) {
  const { data: status } = useApiData<{ enabled: boolean }>("/api/teacher/ai/status");
  const [open, setOpen] = useState(false);
  const [topic, setTopic] = useState("");
  const [size, setSize] = useState<Size>("medium");
  const [teamSize, setTeamSize] = useState("4");
  const [notes, setNotes] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);

  if (!status) return null;

  const generate = async () => {
    setBusy(true);
    setError("");
    setDone(false);
    try {
      const draft = await api<ProjectDraft>("/api/teacher/ai/project-draft", {
        method: "POST",
        body: { moduleId, topic, size, teamSize: Number(teamSize), notes },
      });
      if (
        hasContent &&
        !window.confirm("Заменить текущие название и описание черновиком ИИ?")
      )
        return;
      onDraft(draft);
      setDone(true);
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось получить ответ от ИИ.",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="rounded-xl border border-brand-200 bg-brand-50/50 p-4">
      <button
        aria-expanded={open}
        className="flex w-full items-center justify-between gap-3 text-left"
        onClick={() => setOpen((value) => !value)}
        type="button"
      >
        <span className="text-body-sm font-bold text-brand-800">
          ✨ Составить проект с помощью ИИ
        </span>
        <span aria-hidden="true" className="text-brand-700">
          {open ? "−" : "+"}
        </span>
      </button>

      {open && !status.enabled && (
        <p className="mt-3 text-body-sm text-ink-600">
          ИИ-помощник не подключён. Администратору нужно получить бесплатный
          ключ Google Gemini и указать его в переменной{" "}
          <code className="rounded bg-white px-1">GEMINI_API_KEY</code>.
        </p>
      )}

      {open && status.enabled && (
        <div className="mt-3 space-y-4">
          <p className="text-body-xs text-ink-600">
            ИИ составит <b>проект для команды</b> по теме и лекции выбранного
            модуля. Это черновик: проверьте и отредактируйте его перед
            публикацией.
          </p>

          <label className="block text-body-sm font-semibold text-ink-700">
            Тема проекта
            <input
              className={fieldClass}
              maxLength={300}
              onChange={(event) => setTopic(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === "Enter") event.preventDefault();
              }}
              placeholder="Например, обратная связь и сложные разговоры в команде"
              value={topic}
            />
          </label>

          <fieldset>
            <legend className="text-body-sm font-semibold text-ink-700">
              Размер проекта (по срокам)
            </legend>
            <div className="mt-1.5 grid gap-2 sm:grid-cols-3">
              {sizes.map((item) => (
                <label
                  className={`cursor-pointer rounded-lg border px-3 py-2.5 text-center ${size === item.id ? "border-brand-600 bg-white ring-1 ring-brand-600" : "border-(--color-border) bg-white hover:border-brand-300"}`}
                  key={item.id}
                >
                  <input
                    checked={size === item.id}
                    className="sr-only"
                    name="ai-size"
                    onChange={() => setSize(item.id)}
                    type="radio"
                  />
                  <span className="block text-body-sm font-bold text-ink-900">
                    {item.label}
                  </span>
                  <span className="block text-body-xs text-ink-500">
                    {item.hint}
                  </span>
                </label>
              ))}
            </div>
          </fieldset>

          <div className="grid gap-4 sm:grid-cols-[8rem_minmax(0,1fr)]">
            <label className="block text-body-sm font-semibold text-ink-700">
              Человек в команде
              <input
                className={fieldClass}
                max={8}
                min={2}
                onChange={(event) => setTeamSize(event.target.value)}
                type="number"
                value={teamSize}
              />
            </label>
            <label className="block text-body-sm font-semibold text-ink-700">
              Пожелания (необязательно)
              <input
                className={fieldClass}
                maxLength={1500}
                onChange={(event) => setNotes(event.target.value)}
                placeholder="Например, без программирования или с упором на ретроспективу"
                value={notes}
              />
            </label>
          </div>

          {error && (
            <p className="text-body-sm text-red-600" role="alert">
              {error}
            </p>
          )}
          {done && (
            <p className="text-body-sm text-success-600" role="status">
              Черновик подставлен в форму ниже. Проверьте название и описание.
            </p>
          )}
          <div className="flex flex-wrap items-center gap-3">
            <button
              className="rounded-md bg-brand-600 px-5 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
              disabled={busy || topic.trim().length < 3 || !moduleId}
              onClick={() => void generate()}
              type="button"
            >
              {busy ? "Составляем… это может занять до минуты" : "Составить проект"}
            </button>
          </div>
          <p className="text-body-xs text-ink-500">
            Тема, пожелания и текст лекции отправляются в Google Gemini. ИИ
            может ошибаться — не публикуйте черновик без проверки.
          </p>
        </div>
      )}
    </section>
  );
}
