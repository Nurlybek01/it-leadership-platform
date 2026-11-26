import { useState } from "react";
import { modules } from "../../../../entities/module/model/catalog";
import { navigate } from "../../../../shared/lib/router";
import { Icon } from "../../../../shared/ui/Icon";
import { teamProjects } from "../model/projects";

function SectionTitle({ children }: { children: string }) {
  return (
    <p className="text-label font-bold uppercase tracking-wider text-ink-400">
      {children}
    </p>
  );
}

export function ProjectsPage() {
  const [done, setDone] = useState<Record<string, boolean>>({});
  const [openIds, setOpenIds] = useState<Set<string>>(
    () => new Set(teamProjects.map((project) => project.moduleId)),
  );

  const toggleStep = (key: string) =>
    setDone((current) => ({ ...current, [key]: !current[key] }));

  const toggleOpen = (id: string) =>
    setOpenIds((current) => {
      const next = new Set(current);
      if (!next.delete(id)) next.add(id);
      return next;
    });

  const orderedProjects = [...teamProjects].sort((first, second) => {
    const order = (id: string) =>
      modules.find((module) => module.id === id)?.order ?? 99;
    return order(first.moduleId) - order(second.moduleId);
  });

  const totalSteps = orderedProjects.reduce(
    (sum, project) => sum + project.steps.length,
    0,
  );
  const doneSteps = Object.values(done).filter(Boolean).length;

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
        По одному практическому заданию для команды на каждый модуль. Изучите
        лекции, соберите группу и пройдите шаги по порядку.
      </p>

      <div className="mt-6 flex items-center gap-4 rounded-lg bg-ink-50 p-4">
        <div className="h-2 flex-1 overflow-hidden rounded-pill bg-ink-100">
          <div
            className="h-full rounded-pill bg-brand-500 transition-all"
            style={{ width: `${(doneSteps / totalSteps) * 100}%` }}
          />
        </div>
        <span className="text-body-xs font-bold text-ink-600">
          {doneSteps} из {totalSteps} шагов
        </span>
      </div>

      <div className="mt-8 space-y-5">
        {orderedProjects.map((project) => {
          const module = modules.find((item) => item.id === project.moduleId);
          const isOpen = openIds.has(project.moduleId);
          const projectDone = project.steps.filter(
            (_, index) => done[`${project.moduleId}:${index}`],
          ).length;
          const modulePath = `/dashboard/modules/${project.moduleId}`;

          return (
            <article
              className="rounded-xl border border-(--color-border)"
              key={project.moduleId}
            >
              <button
                aria-expanded={isOpen}
                className="flex w-full items-start gap-4 p-5 text-left"
                onClick={() => toggleOpen(project.moduleId)}
              >
                <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-brand-50 text-body-sm font-bold text-brand-700">
                  {module?.order}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block text-body-xs font-bold uppercase text-brand-600">
                    Модуль: {module?.title}
                  </span>
                  <span className="mt-1 block text-heading-md font-bold text-ink-950">
                    {project.title}
                  </span>
                  <span className="mt-1 block text-body-sm text-ink-600">
                    {project.goal}
                  </span>
                </span>
                <span className="shrink-0 rounded-pill bg-brand-50 px-3 py-1 text-body-xs font-bold text-brand-700">
                  {projectDone}/{project.steps.length}
                </span>
              </button>

              {isOpen && (
                <div className="space-y-6 border-t border-(--color-border) bg-ink-50/50 p-5 sm:p-6">
                  <div className="rounded-lg border border-dashed border-brand-200 bg-brand-50 p-4">
                    <p className="text-body-sm font-bold text-brand-900">
                      Сценарий
                    </p>
                    <p className="mt-1 text-body-sm leading-relaxed text-brand-800">
                      {project.scenario}
                    </p>
                  </div>

                  <div className="flex flex-wrap gap-3 text-body-xs font-semibold text-ink-600">
                    <span className="rounded-md bg-white px-3 py-1.5">
                      Время: {project.duration}
                    </span>
                    <span className="rounded-md bg-white px-3 py-1.5">
                      Команда: {project.teamSize}
                    </span>
                  </div>

                  <div>
                    <SectionTitle>Роли в команде</SectionTitle>
                    <ul className="mt-2 grid gap-2 sm:grid-cols-2">
                      {project.roles.map((role) => (
                        <li
                          className="rounded-lg border border-(--color-border) bg-white p-3"
                          key={role.role}
                        >
                          <p className="text-body-sm font-bold text-ink-800">
                            {role.role}
                          </p>
                          <p className="mt-0.5 text-body-xs text-ink-500">
                            {role.duty}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </div>

                  <div>
                    <SectionTitle>Шаги</SectionTitle>
                    <ul className="mt-2 space-y-2">
                      {project.steps.map((step, index) => {
                        const key = `${project.moduleId}:${index}`;
                        return (
                          <li key={key}>
                            <label className="flex cursor-pointer items-start gap-3 rounded-lg border border-(--color-border) bg-white p-3">
                              <input
                                checked={Boolean(done[key])}
                                className="mt-1 size-4 accent-brand-600"
                                onChange={() => toggleStep(key)}
                                type="checkbox"
                              />
                              <span
                                className={`text-body-sm ${done[key] ? "text-ink-400 line-through" : "text-ink-800"}`}
                              >
                                <span className="font-bold">{index + 1}.</span>{" "}
                                {step}
                              </span>
                            </label>
                          </li>
                        );
                      })}
                    </ul>
                  </div>

                  <div className="grid gap-5 sm:grid-cols-2">
                    <div>
                      <SectionTitle>Что сдать</SectionTitle>
                      <ul className="mt-2 list-disc space-y-1.5 pl-5 text-body-sm text-ink-700">
                        {project.deliverables.map((item) => (
                          <li key={item}>{item}</li>
                        ))}
                      </ul>
                    </div>
                    <div>
                      <SectionTitle>Критерии оценки</SectionTitle>
                      <ul className="mt-2 space-y-1.5 text-body-sm text-ink-700">
                        {project.criteria.map((item) => (
                          <li className="flex items-start gap-2" key={item}>
                            <Icon
                              name="check"
                              className="mt-0.5 size-4 shrink-0 text-success-500"
                            />
                            {item}
                          </li>
                        ))}
                      </ul>
                    </div>
                  </div>

                  <a
                    className="inline-flex items-center gap-2 text-body-sm font-bold text-brand-700 hover:text-brand-900"
                    href={modulePath}
                    onClick={(event) => {
                      if (event.button !== 0 || event.metaKey || event.ctrlKey)
                        return;
                      event.preventDefault();
                      navigate(modulePath);
                    }}
                  >
                    Открыть лекции модуля
                    <Icon name="arrow" className="size-4" />
                  </a>
                </div>
              )}
            </article>
          );
        })}
      </div>
    </section>
  );
}
