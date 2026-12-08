import type { ModuleSummary } from "../../../entities/module/model/lecture";
import type { ModuleTask } from "../../../entities/task/model/types";
import { navigate } from "../../../shared/lib/router";
import { useApiData } from "../../../shared/lib/useApiData";
import { SemesterWeekCard } from "../../../entities/semester/ui/SemesterWeekCard";
import { Icon } from "../../../shared/ui/Icon";
import {
  teacherActions,
  useTeacherState,
  useTeacherStudents,
} from "../../../pages/teacher/model/teacherStore";

export function TeacherOverview({ name }: { name: string }) {
  const { tasksVersion } = useTeacherState();
  const { data: tasks } = useApiData<ModuleTask[]>("/api/tasks", tasksVersion);
  const { data: modules } = useApiData<ModuleSummary[]>("/api/modules");
  const { students, studentsLoading } = useTeacherStudents();
  const { data: pending } = useApiData<{ pending: number }>(
    "/api/teacher/submissions/pending",
    tasksVersion,
  );

  return (
    <>
      <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">
            Кабинет преподавателя
          </p>
          <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950 sm:text-display-md">
            Привет, {name.split(" ")[0]}!
          </h1>
          <p className="mt-3 text-body-md text-ink-500">
            Управляйте учебной программой и следите за прогрессом студентов.
          </p>
        </div>
        <button
          className="inline-flex items-center justify-center gap-2 rounded-md bg-brand-600 px-5 py-3.5 text-body-sm font-bold text-white transition-colors hover:bg-brand-700"
          onClick={() => {
            teacherActions.openTaskForm();
            navigate("/dashboard/tasks");
          }}
        >
          Добавить проект <Icon name="arrow" className="size-4" />
        </button>
      </div>

      <div className="mt-8 -mb-2">
        <SemesterWeekCard editable />
      </div>

      <section className="mt-8 rounded-xl bg-linear-to-br from-brand-700 to-brand-500 p-6 text-white shadow-(--shadow-card) sm:p-8">
        <div className="flex flex-col justify-between gap-6 md:flex-row md:items-end">
          <div>
            <p className="text-label font-bold uppercase text-brand-200">
              Рабочее пространство курса
            </p>
            <h2 className="mt-3 font-display text-heading-xl font-bold sm:text-display-md">
              Управление обучением
            </h2>
            <p className="mt-3 max-w-2xl text-body-md text-brand-100">
              Материалы, задания, оценки и группы доступны в разделах курса.
            </p>
          </div>
          <span className="w-fit rounded-pill bg-white/15 px-3 py-1.5 text-body-xs font-bold">
            {studentsLoading ? "Загрузка…" : `Студентов: ${students.length}`}
          </span>
        </div>
      </section>

      <section className="mt-8 grid gap-4 md:grid-cols-4">
        <Stat
          value={studentsLoading ? "…" : String(students.length)}
          label="Студентов"
          color="bg-brand-500"
        />
        <Stat
          value={
            modules
              ? String(modules.filter((module) => module.published).length)
              : "…"
          }
          label="Активных модулей"
          color="bg-brand-500"
        />
        <Stat
          value={pending ? String(pending.pending) : "…"}
          label="Работ ждут проверки"
          color="bg-accent-500"
        />
        <Stat
          value={tasks ? String(tasks.filter((task) => task.published).length) : "…"}
          label="Активных проектов"
          color="bg-success-500"
        />
      </section>
    </>
  );
}

function Stat({
  value,
  label,
  color,
}: {
  value: string;
  label: string;
  color: string;
}) {
  return (
    <article className="rounded-xl border border-(--color-border) bg-white p-5 shadow-(--shadow-card)">
      <div className={`size-2.5 rounded-full ${color}`} />
      <p className="mt-5 text-data-xl font-bold text-ink-950">{value}</p>
      <p className="mt-1 text-body-sm text-ink-500">{label}</p>
    </article>
  );
}
