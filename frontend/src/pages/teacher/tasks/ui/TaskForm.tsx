import { useState } from "react";
import type { FormEvent } from "react";
import type { ModuleSummary } from "../../../../entities/module/model/lecture";
import type { ModuleTask } from "../../../../entities/task/model/types";
import { useSemester } from "../../../../entities/semester/model/useSemester";
import { formatDue } from "../../../../entities/task/model/types";
import { api } from "../../../../shared/api/client";
import { MarkdownEditor } from "../../../../shared/ui/MarkdownEditor";
import { Modal } from "../../../../shared/ui/Modal";
import { AiAssistant } from "./AiAssistant";

const inputClass =
  "mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500";
const labelClass = "block text-body-sm font-semibold text-ink-700";

// task === undefined — создание нового задания, иначе редактирование.
export function TaskForm({
  task,
  modules,
  onClose,
  onSaved,
}: {
  task?: ModuleTask;
  modules: ModuleSummary[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [moduleId, setModuleId] = useState(task?.moduleId ?? modules[0]?.id ?? "");
  const [week, setWeek] = useState(String(task?.week ?? 1));
  const [dueDate, setDueDate] = useState(task?.dueDate ?? "");
  const [title, setTitle] = useState(task?.title ?? "");
  const [description, setDescription] = useState(task?.description ?? "");
  const [published, setPublished] = useState(task?.published ?? false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const { data: semester } = useSemester();

  // Срок: от сегодняшнего дня до последнего дня семестра. Неизменённый срок уже сохранённого
  // проекта не проверяем, чтобы его можно было редактировать, даже если срок прошёл.
  const [today] = useState(() =>
    new Date(Date.now() - new Date().getTimezoneOffset() * 60_000)
      .toISOString()
      .slice(0, 10),
  );
  const endDate = semester?.endDate;
  const dueUnchanged = Boolean(task) && dueDate === task?.dueDate;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setError("");
    try {
      const body = {
        moduleId,
        title,
        description,
        week: Number(week),
        dueDate,
        published,
      };
      if (task) await api(`/api/tasks/${task.id}`, { method: "PUT", body });
      else await api("/api/tasks", { method: "POST", body });
      onSaved();
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось сохранить проект.",
      );
      setSaving(false);
    }
  };

  return (
    <Modal
      onClose={onClose}
      size="lg"
      title={task ? "Редактирование проекта" : "Новый проект для команд"}
    >
      {modules.length === 0 ? (
        <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-600">
          Сначала создайте хотя бы один модуль во вкладке «Модули»: каждое
          проект привязывается к модулю.
        </p>
      ) : (
        <form className="mt-6 space-y-4" onSubmit={(event) => void submit(event)}>
          <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_7rem_11rem]">
            <label className={labelClass}>
              Модуль
              <select
                className={`${inputClass} bg-white`}
                onChange={(event) => setModuleId(event.target.value)}
                required
                value={moduleId}
              >
                {modules.map((module) => (
                  <option key={module.id} value={module.id}>
                    {module.title}
                  </option>
                ))}
              </select>
            </label>
            <label className={labelClass}>
              Неделя
              <input
                className={inputClass}
                max={52}
                min={1}
                onChange={(event) => setWeek(event.target.value)}
                required
                type="number"
                value={week}
              />
            </label>
            <label className={labelClass}>
              Срок сдачи
              <input
                className={inputClass}
                max={dueUnchanged ? undefined : endDate}
                min={dueUnchanged ? undefined : today}
                onChange={(event) => setDueDate(event.target.value)}
                type="date"
                value={dueDate}
              />
              <span className="mt-1.5 block text-body-xs font-normal text-ink-500">
                {endDate
                  ? `Не раньше сегодняшнего дня и не позже ${formatDue(endDate)} — конца семестра.`
                  : semester
                    ? "Не раньше сегодняшнего дня. Дата начала семестра не задана — верхняя граница не проверяется."
                    : ""}
              </span>
            </label>
          </div>

          <AiAssistant
            hasContent={Boolean(title.trim() || description.trim())}
            moduleId={moduleId}
            onDraft={(draft) => {
              setTitle(draft.title);
              setDescription(draft.description);
            }}
          />

          <label className={labelClass}>
            Название
            <input
              className={inputClass}
              maxLength={150}
              onChange={(event) => setTitle(event.target.value)}
              placeholder="Например, Устав команды: «Как мы работаем»"
              required
              value={title}
            />
          </label>

          <div>
            <label className={labelClass} htmlFor="task-description">
              Что нужно сделать (Markdown)
            </label>
            <MarkdownEditor
              id="task-description"
              maxLength={20000}
              minHeightClass="min-h-64"
              onChange={setDescription}
              placeholder={
                "**Цель.** …\n\n## Шаги\n\n1. …\n2. …\n\n## Что сдать\n\n- …"
              }
              value={description}
            />
          </div>

          <label className="flex items-center gap-3 text-body-sm font-semibold text-ink-700">
            <input
              checked={published}
              className="size-4 accent-brand-600"
              onChange={(event) => setPublished(event.target.checked)}
              type="checkbox"
            />
            Опубликовано (видно студентам)
          </label>

          {error && (
            <p className="text-body-sm text-red-600" role="alert">
              {error}
            </p>
          )}
          <button
            className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={saving}
            type="submit"
          >
            {saving ? "Сохраняем…" : task ? "Сохранить" : "Добавить проект"}
          </button>
        </form>
      )}
    </Modal>
  );
}
