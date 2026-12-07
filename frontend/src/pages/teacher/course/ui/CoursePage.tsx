import type { ModuleSummary } from "../../../../entities/module/model/lecture";
import type { ModuleTask } from "../../../../entities/task/model/types";
import { navigate } from "../../../../shared/lib/router";
import { useApiData } from "../../../../shared/lib/useApiData";
import { useTeacherStudents } from "../../model/teacherStore";

export function CoursePage() {
  const { data: modules, error: modulesError, loading: modulesLoading } =
    useApiData<ModuleSummary[]>("/api/modules");
  const { data: tasks, error: tasksError, loading: tasksLoading } =
    useApiData<ModuleTask[]>("/api/tasks");
  const { students, studentsError, studentsLoading } = useTeacherStudents();

  const publishedModules = modules?.filter((module) => module.published).length;
  const publishedTasks = tasks?.filter((task) => task.published).length;

  return (
    <section
      className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="teacher-course-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Учебный курс
      </p>
      <h2
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="teacher-course-title"
      >
        Материалы и управление
      </h2>
      <p className="mt-2 max-w-3xl text-body-md leading-relaxed text-ink-600">
        Управляйте содержанием курса, заданиями, оценками и учебными группами.
        Выберите раздел, чтобы перейти к его настройке.
      </p>

      {(modulesError || tasksError || studentsError) && (
        <p
          className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
          role="alert"
        >
          Не удалось загрузить часть данных:{" "}
          {[modulesError, tasksError, studentsError].filter(Boolean).join("; ")}
        </p>
      )}

      <div className="mt-7 grid gap-4 md:grid-cols-2">
        <CourseAction
          title="Лекционные модули"
          description="Создавайте материалы, добавляйте видео и файлы, публикуйте лекции."
          count={
            modulesLoading
              ? "Загрузка…"
              : modulesError
                ? "Нет данных"
                : `${publishedModules} опубликовано · ${modules?.length ?? 0} всего`
          }
          actionLabel="Открыть модули"
          onClick={() => navigate("/dashboard/modules")}
        />
        <CourseAction
          title="Задания"
          description="Создавайте задания по неделям, редактируйте их и управляйте публикацией."
          count={
            tasksLoading
              ? "Загрузка…"
              : tasksError
                ? "Нет данных"
                : `${publishedTasks} опубликовано · ${tasks?.length ?? 0} всего`
          }
          actionLabel="Открыть задания"
          onClick={() => navigate("/dashboard/tasks")}
        />
        <CourseAction
          title="Журнал оценок"
          description="Просматривайте оценки по учебным группам и вносите изменения вручную."
          count="РК1 · РК2 · экзамен"
          actionLabel="Открыть журнал"
          onClick={() => navigate("/dashboard/journal")}
        />
        <CourseAction
          title="Студенты"
          description="Просматривайте зарегистрированных студентов, их учебные группы и направления."
          count={
            studentsLoading
              ? "Загрузка…"
              : studentsError
                ? "Нет данных"
                : `${students.length} студентов`
          }
          actionLabel="Открыть студентов"
          onClick={() => navigate("/dashboard/students")}
        />
        <CourseAction
          title="Учебные группы"
          description="Создавайте группы и назначайте студентов для работы с курсом."
          count="Управление составом и распределением"
          actionLabel="Открыть группы"
          onClick={() => navigate("/dashboard/groups")}
        />
      </div>
    </section>
  );
}

function CourseAction({
  title,
  description,
  count,
  actionLabel,
  onClick,
}: {
  title: string;
  description: string;
  count: string;
  actionLabel: string;
  onClick: () => void;
}) {
  return (
    <article className="flex flex-col rounded-xl border border-(--color-border) p-5">
      <h3 className="text-heading-md font-bold text-ink-900">{title}</h3>
      <p className="mt-2 flex-1 text-body-sm leading-relaxed text-ink-600">
        {description}
      </p>
      <p className="mt-4 text-body-xs font-semibold text-ink-500">{count}</p>
      <button
        className="mt-4 w-fit rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-brand-700"
        onClick={onClick}
        type="button"
      >
        {actionLabel}
      </button>
    </article>
  );
}
