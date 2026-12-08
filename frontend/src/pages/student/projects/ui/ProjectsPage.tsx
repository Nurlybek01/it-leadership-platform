import { useState } from "react";
import {
  formatDue,
  isOverdue,
  type ModuleTask,
} from "../../../../entities/task/model/types";
import { navigate } from "../../../../shared/lib/router";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { Icon } from "../../../../shared/ui/Icon";
import { Markdown } from "../../../../shared/ui/Markdown";
import { ProjectRules } from "../../../../entities/task/ui/ProjectRules";
import { isCurrentWeek, useSemester } from "../../../../entities/semester/model/useSemester";
import type { Submission } from "../../../../entities/submission/model/types";
import { StatusChip } from "../../../../entities/submission/ui/StatusChip";
import {
  SubmissionPanel,
  type TeamOption,
} from "../../../../entities/submission/ui/SubmissionPanel";

type ModuleGroup = { moduleId: string; moduleTitle: string; tasks: ModuleTask[] };

// API отдаёт задания уже в порядке «модуль → неделя», поэтому группируем по ходу списка.
function groupByModule(tasks: ModuleTask[]): ModuleGroup[] {
  const groups: ModuleGroup[] = [];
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

export function ProjectsPage() {
  const { data: tasks, error, loading } = useApiData<ModuleTask[]>("/api/tasks");
  const [openIds, setOpenIds] = useState<Set<string>>(new Set());
  const [hasInteracted, setHasInteracted] = useState(false);
  const [taskStartError, setTaskStartError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);
  const { data: submissions } = useApiData<Submission[]>("/api/submissions", reloadKey);
  const { data: teams } = useApiData<TeamOption[]>("/api/teams");
  const { data: semester } = useSemester();
  const submissionByTask = new Map((submissions ?? []).map((item) => [item.taskId, item]));

  const recordTaskStart = (id: string) => {
    setTaskStartError("");
    void api<void>(`/api/tasks/${id}/start`, { method: "POST" }).catch(
      (requestError: unknown) => {
        setTaskStartError(
          requestError instanceof Error
            ? requestError.message
            : "Не удалось записать начало задания.",
        );
      },
    );
  };

  const firstId = tasks?.[0]?.id;
  const isOpen = (id: string) =>
    openIds.has(id) || (!hasInteracted && id === firstId);

  const toggle = (id: string) => {
    const currentlyOpen = isOpen(id);
    if (!currentlyOpen) recordTaskStart(id);
    setHasInteracted(true);
    setOpenIds((current) => {
      const next = new Set(current);
      if (currentlyOpen) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const groups = groupByModule(tasks ?? []);

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="student-projects-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Раздел студента
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-projects-title"
      >
        Командные проекты
      </h1>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Проекты для команды по неделям. Каждый относится к модулю: сначала
        изучите лекцию, затем выполните проект вместе с командой.
      </p>

      {loading && (
        <p className="mt-8 text-body-sm text-ink-500" role="status">
          Загружаем проекты…
        </p>
      )}
      {error && (
        <p className="mt-8 text-body-sm text-red-600" role="alert">
          Не удалось загрузить проекты: {error}
        </p>
      )}
      {taskStartError && (
        <p className="mt-4 text-body-sm text-red-600" role="alert">
          Не удалось записать начало задания: {taskStartError}
        </p>
      )}
      {tasks && tasks.length === 0 && (
        <p className="mt-8 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          Преподаватель пока не опубликовал проекты.
        </p>
      )}

      <div className="mt-8 space-y-8">
        {groups.map((group) => (
          <section key={group.moduleId} aria-label={group.moduleTitle}>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="text-heading-md font-bold text-ink-900">
                {group.moduleTitle}
              </h2>
              <a
                className="inline-flex items-center gap-1.5 text-body-xs font-semibold text-brand-700 hover:text-brand-900"
                href={`/dashboard/modules/${group.moduleId}`}
                onClick={(event) => {
                  if (
                    event.button !== 0 ||
                    event.metaKey ||
                    event.ctrlKey ||
                    event.shiftKey ||
                    event.altKey
                  )
                    return;
                  event.preventDefault();
                  navigate(`/dashboard/modules/${group.moduleId}`);
                }}
              >
                Лекция модуля
                <Icon name="arrow" className="size-3.5" />
              </a>
            </div>

            <ul className="mt-3 space-y-3">
              {group.tasks.map((task) => {
                const open = isOpen(task.id);
                const overdue = isOverdue(task);
                const submission = submissionByTask.get(task.id);
                const thisWeek = isCurrentWeek(semester, task.week);
                return (
                  <li
                    className="rounded-xl border border-(--color-border)"
                    key={task.id}
                  >
                    <button
                      aria-expanded={open}
                      className="flex w-full flex-wrap items-center gap-3 p-4 text-left sm:flex-nowrap"
                      onClick={() => toggle(task.id)}
                    >
                      <span className="shrink-0 rounded-md bg-brand-50 px-2.5 py-1 text-[11px] font-bold text-brand-700">
                        Неделя {task.week}
                      </span>
                      {thisWeek && (
                        <span className="shrink-0 rounded-md bg-brand-600 px-2.5 py-1 text-[11px] font-bold text-white">
                          Эта неделя
                        </span>
                      )}
                      <span className="min-w-0 flex-1 text-body-md font-bold text-ink-900">
                        {task.title}
                      </span>
                      {submissions && <StatusChip status={submission?.status} />}
                      <span
                        className={`shrink-0 rounded-full px-2.5 py-1 text-[11px] font-bold ${overdue ? "bg-ink-100 text-ink-500" : "bg-warning-50 text-warning-600"}`}
                      >
                        {task.dueDate
                          ? overdue
                            ? `Срок прошёл · ${formatDue(task.dueDate)}`
                            : `до ${formatDue(task.dueDate)}`
                          : "Без срока"}
                      </span>
                      <Icon
                        name="arrow"
                        className={`size-4 shrink-0 text-ink-400 transition-transform ${open ? "rotate-90" : ""}`}
                      />
                    </button>
                    {open && (
                      <div className="border-t border-(--color-border) p-5 sm:p-6">
                        <ProjectRules />
                        {task.description.trim() ? (
                          <Markdown>{task.description}</Markdown>
                        ) : (
                          <p className="text-body-sm text-ink-500">
                            Подробное описание пока не добавлено.
                          </p>
                        )}
                        {submissions && teams && (
                          <SubmissionPanel
                            key={`${task.id}:${submission?.updatedAt ?? "new"}`}
                            onSaved={() => setReloadKey((key) => key + 1)}
                            submission={submission}
                            taskId={task.id}
                            teams={teams}
                          />
                        )}
                      </div>
                    )}
                  </li>
                );
              })}
            </ul>
          </section>
        ))}
      </div>

      {tasks && tasks.length > 0 && (
        <p className="mt-8 rounded-lg bg-ink-50 p-3 text-body-xs text-ink-500">
          Репозиторий команды создаёт лидер во вкладке «Команда». Преподаватель
          видит ваш README, коммиты и Kanban-доску.
        </p>
      )}
    </section>
  );
}
