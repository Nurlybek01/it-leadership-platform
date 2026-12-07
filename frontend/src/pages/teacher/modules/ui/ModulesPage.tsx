import { useState } from "react";
import {
  countLabel,
  type LectureModule,
  type ModuleSummary,
} from "../../../../entities/module/model/lecture";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { ModuleEditor } from "./ModuleEditor";

type View = { mode: "list" } | { mode: "edit"; id: string | null };

const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "Неизвестная ошибка";

export function ModulesPage() {
  const [view, setView] = useState<View>({ mode: "list" });
  const [reloadKey, setReloadKey] = useState(0);
  const [actionError, setActionError] = useState("");
  const { data: modules, error, loading } = useApiData<ModuleSummary[]>(
    "/api/modules",
    reloadKey,
  );

  const reload = () => setReloadKey((key) => key + 1);

  const run = async (action: () => Promise<unknown>) => {
    setActionError("");
    try {
      await action();
      reload();
    } catch (requestError) {
      setActionError(errorText(requestError));
    }
  };

  const move = (id: string, direction: -1 | 1) =>
    run(() => api(`/api/modules/${id}/move`, { method: "POST", body: { direction } }));

  const togglePublished = (id: string) =>
    run(async () => {
      const full = await api<LectureModule>(`/api/modules/${id}`);
      await api(`/api/modules/${id}`, {
        method: "PUT",
        body: {
          title: full.title,
          description: full.description,
          content: full.content,
          published: !full.published,
        },
      });
    });

  const remove = (module: ModuleSummary) => {
    if (!window.confirm(`Удалить модуль «${module.title}» вместе с видео, файлами и заданиями?`)) return;
    void run(() => api(`/api/modules/${module.id}`, { method: "DELETE" }));
  };

  const publishedCount = modules?.filter((m) => m.published).length ?? 0;

  return (
    <section className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-label font-bold uppercase tracking-wider text-brand-600">
            Лекционные материалы
          </p>
          <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">Модули</h1>
          <p className="mt-2 max-w-2xl text-body-md text-ink-600">
            Лекции с видео и файлами. Студенты видят только опубликованные модули.
          </p>
          {modules && view.mode === "list" && (
            <p className="mt-2 text-body-sm text-ink-500">
              {countLabel(modules.length, ["модуль", "модуля", "модулей"])} · опубликовано {publishedCount}
            </p>
          )}
        </div>
        {view.mode === "list" && (
          <button
            className="rounded-md bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700"
            onClick={() => setView({ mode: "edit", id: null })}
          >
            Создать модуль
          </button>
        )}
      </div>

      {view.mode === "edit" ? (
        <ModuleEditor
          key={view.id ?? "new"}
          moduleId={view.id}
          onBack={() => {
            reload();
            setView({ mode: "list" });
          }}
        />
      ) : (
        <>
          {loading && (
            <p className="mt-6 text-body-sm text-ink-500" role="status">
              Загружаем модули…
            </p>
          )}
          {(error || actionError) && (
            <p className="mt-6 text-body-sm text-red-600" role="alert">
              {error ?? actionError}
            </p>
          )}
          {modules && modules.length === 0 && (
            <p className="mt-6 text-body-sm text-ink-500">
              Модулей пока нет. Нажмите «Создать модуль», чтобы загрузить первую лекцию.
            </p>
          )}

          <ul className="mt-6 space-y-3">
            {modules?.map((module, index) => (
              <li
                className="flex flex-col gap-4 rounded-lg border border-(--color-border) p-4 sm:flex-row sm:items-center"
                key={module.id}
              >
                <span className="grid size-10 shrink-0 place-items-center rounded-md bg-brand-50 text-body-sm font-bold text-brand-700">
                  {index + 1}
                </span>
                <button
                  className="min-w-0 flex-1 text-left"
                  onClick={() => setView({ mode: "edit", id: module.id })}
                >
                  <p className="truncate text-body-md font-bold text-ink-900">{module.title}</p>
                  <p className="mt-1 text-body-xs text-ink-500">
                    {countLabel(module.videoCount, ["видео", "видео", "видео"])} ·{" "}
                    {countLabel(module.fileCount, ["файл", "файла", "файлов"])}
                  </p>
                </button>
                <span
                  className={`w-fit rounded-pill px-2.5 py-1 text-[10px] font-bold ${module.published ? "bg-success-50 text-success-600" : "bg-warning-100 text-warning-600"}`}
                >
                  {module.published ? "Опубликован" : "Черновик"}
                </span>
                <div className="flex flex-wrap items-center gap-2">
                  <button
                    className="rounded-md border border-brand-200 bg-white px-3 py-2 text-body-xs font-bold text-brand-700 hover:border-brand-400"
                    onClick={() => setView({ mode: "edit", id: module.id })}
                  >
                    Редактировать
                  </button>
                  <button
                    className="rounded-md px-3 py-2 text-body-xs font-bold text-ink-600 hover:text-ink-900"
                    onClick={() => void togglePublished(module.id)}
                  >
                    {module.published ? "Снять с публикации" : "Опубликовать"}
                  </button>
                  <button
                    className="rounded-md px-3 py-2 text-body-xs font-bold text-ink-400 hover:text-danger-600"
                    onClick={() => remove(module)}
                  >
                    Удалить
                  </button>
                  <div className="flex flex-col">
                    <button
                      aria-label="Поднять модуль"
                      className="text-ink-400 hover:text-ink-800 disabled:opacity-30"
                      disabled={index === 0}
                      onClick={() => void move(module.id, -1)}
                    >
                      ▲
                    </button>
                    <button
                      aria-label="Опустить модуль"
                      className="text-ink-400 hover:text-ink-800 disabled:opacity-30"
                      disabled={index === modules.length - 1}
                      onClick={() => void move(module.id, 1)}
                    >
                      ▼
                    </button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
