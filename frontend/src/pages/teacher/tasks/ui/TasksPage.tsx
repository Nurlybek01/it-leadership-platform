import { useState } from "react";
import type { ModuleSummary } from "../../../../entities/module/model/lecture";
import {
  formatDue,
  isOverdue,
  type ModuleTask,
} from "../../../../entities/task/model/types";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { teacherActions, useTeacherState } from "../../model/teacherStore";
import { TaskForm } from "./TaskForm";

const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "Неизвестная ошибка";

function groupByModule(tasks: ModuleTask[]) {
  const groups: { moduleId: string; moduleTitle: string; tasks: ModuleTask[] }[] = [];
  for (const task of tasks) {
    const last = groups[groups.length - 1];
    if (last?.moduleId === task.moduleId) last.tasks.push(task);
    else
      groups.push({
        moduleId: task.moduleId,
        moduleTitle: task.moduleTitle,
        tasks: [task],
      });
  }
  return groups;
}

export function TasksPage() {
  const { taskFormOpen, tasksVersion } = useTeacherState();
  const [editing, setEditing] = useState<ModuleTask | null>(null);
  const [actionError, setActionError] = useState("");
  const { data: tasks, error, loading } = useApiData<ModuleTask[]>(
    "/api/tasks",
    tasksVersion,
  );
  const { data: modules } = useApiData<ModuleSummary[]>("/api/modules");

  const run = async (action: () => Promise<unknown>) => {
    setActionError("");
    try {
      await action();
      teacherActions.tasksChanged();
    } catch (requestError) {
      setActionError(errorText(requestError));
    }
  };

  const togglePublished = (task: ModuleTask) =>
    run(() =>
      api(`/api/tasks/${task.id}`, {
        method: "PUT",
        body: {
          moduleId: task.moduleId,
          title: task.title,
          description: task.description,
          week: task.week,
          dueDate: task.dueDate,
          published: !task.published,
        },
      }),
    );

  const remove = (task: ModuleTask) => {
    if (!window.confirm(`Удалить проект «${task.title}»?`)) return;
    void run(() => api(`/api/tasks/${task.id}`, { method: "DELETE" }));
  };

  const closeForm = () => {
    setEditing(null);
    teacherActions.closeTaskForm();
  };

  const groups = groupByModule(tasks ?? []);
  const publishedCount = tasks?.filter((task) => task.published).length ?? 0;

  return (
    <>
      <section className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
        <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
          <div>
            <p className="text-label font-bold uppercase tracking-wider text-brand-600">
              Проекты для команд
            </p>
            <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">
              Проекты по неделям
            </h1>
            <p className="mt-2 max-w-2xl text-body-md text-ink-600">
              Проекты для команд, сгруппированные по модулям. Студенты видят только опубликованные. В начале описания каждого проекта студентам автоматически показывается инструкция по работе с репозиторием.
            </p>
            {tasks && (
              <p className="mt-2 text-body-sm text-ink-500">
                Всего {tasks.length} · опубликовано {publishedCount}
              </p>
            )}
          </div>
          <button
            className="rounded-md bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700"
            onClick={teacherActions.openTaskForm}
          >
            Добавить проект
          </button>
        </div>

        {loading && (
          <p className="mt-6 text-body-sm text-ink-500" role="status">
            Загружаем проекты…
          </p>
        )}
        {(error || actionError) && (
          <p className="mt-6 text-body-sm text-red-600" role="alert">
            {error ?? actionError}
          </p>
        )}
        {tasks && tasks.length === 0 && (
          <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
            Проектов пока нет. Нажмите «Добавить проект»: студенты увидят его во
            вкладке «Проекты» после публикации.
          </p>
        )}

        <div className="mt-6 space-y-6">
          {groups.map((group) => (
            <div key={group.moduleId}>
              <h3 className="text-body-md font-bold text-ink-900">
                {group.moduleTitle}
              </h3>
              <ul className="mt-2 divide-y divide-(--color-border) rounded-lg border border-(--color-border)">
                {group.tasks.map((task) => (
                  <li
                    className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center"
                    key={task.id}
                  >
                    <span className="w-fit shrink-0 rounded-md bg-brand-50 px-2.5 py-1 text-[11px] font-bold text-brand-700">
                      Неделя {task.week}
                    </span>
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-body-sm font-bold text-ink-800">
                        {task.title}
                      </p>
                      <p
                        className={`mt-0.5 text-body-xs ${isOverdue(task) ? "text-ink-400" : "text-ink-500"}`}
                      >
                        {task.dueDate
                          ? `Срок: ${formatDue(task.dueDate)}${isOverdue(task) ? " (прошёл)" : ""}`
                          : "Без срока"}
                      </p>
                    </div>
                    <span
                      className={`w-fit rounded-pill px-2.5 py-1 text-[10px] font-bold ${task.published ? "bg-success-50 text-success-600" : "bg-warning-100 text-warning-600"}`}
                    >
                      {task.published ? "Опубликовано" : "Черновик"}
                    </span>
                    <div className="flex flex-wrap items-center gap-2">
                      <button
                        className="rounded-md border border-brand-200 bg-white px-3 py-2 text-body-xs font-bold text-brand-700 hover:border-brand-400"
                        onClick={() => setEditing(task)}
                      >
                        Изменить
                      </button>
                      <button
                        className="rounded-md px-3 py-2 text-body-xs font-bold text-ink-600 hover:text-ink-900"
                        onClick={() => void togglePublished(task)}
                      >
                        {task.published ? "Снять" : "Опубликовать"}
                      </button>
                      <button
                        className="rounded-md px-3 py-2 text-body-xs font-bold text-ink-400 hover:text-danger-600"
                        onClick={() => remove(task)}
                      >
                        Удалить
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      </section>

      {(editing || taskFormOpen) && (
        <TaskForm
          key={editing?.id ?? "new"}
          modules={modules ?? []}
          onClose={closeForm}
          onSaved={() => {
            setEditing(null);
            teacherActions.tasksChanged();
          }}
          task={editing ?? undefined}
        />
      )}
    </>
  );
}
