import { useState } from "react";
import { api } from "../../../../shared/api/client";
import { useTeacherStudents, type Student } from "../../model/teacherStore";

export function StudentsPage() {
  const { students, studentsError, studentsLoading } = useTeacherStudents();
  return (
    <StudentsPanel
      students={students}
      error={studentsError}
      isLoading={studentsLoading}
    />
  );
}

function StudentsPanel({
  students,
  error,
  isLoading,
}: {
  students: Student[];
  error: string;
  isLoading: boolean;
}) {
  const [reset, setReset] = useState<{ name: string; password: string } | null>(null);
  const [resetError, setResetError] = useState("");

  const resetPassword = async (student: Student) => {
    if (
      !window.confirm(
        `Выдать ${student.name} временный пароль? Старый пароль перестанет работать.`,
      )
    )
      return;
    setResetError("");
    try {
      const { password } = await api<{ password: string }>(
        `/api/students/${student.id}/password-reset`,
        { method: "POST" },
      );
      setReset({ name: student.name, password });
    } catch (requestError) {
      setReset(null);
      setResetError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось сбросить пароль.",
      );
    }
  };

  return (
    <section className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-label font-bold uppercase tracking-wider text-brand-600">
            Все аккаунты студентов
          </p>
          <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">
            Студенты
          </h1>
          <p className="mt-2 max-w-2xl text-body-md text-ink-600">
            Все зарегистрированные студенты, их учебные группы и направления.
          </p>
        </div>
        <span className="rounded-pill bg-brand-50 px-3 py-1.5 text-body-xs font-bold text-brand-700">
          Всего: {students.length}
        </span>
      </div>
      {error && (
        <p
          className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
          role="alert"
        >
          Не удалось загрузить список студентов: {error}
        </p>
      )}
      {resetError && (
        <p className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
          {resetError}
        </p>
      )}
      {reset && (
        <div className="mt-5 rounded-lg border border-brand-200 bg-brand-50 p-4" role="status">
          <p className="text-body-sm text-ink-700">
            Временный пароль для <b>{reset.name}</b> (показывается один раз,
            передайте его студенту — он сможет сменить его в профиле):
          </p>
          <p className="mt-2 flex flex-wrap items-center gap-3">
            <code className="rounded-md bg-white px-3 py-1.5 text-body-md font-bold tracking-wider text-ink-900 select-all">
              {reset.password}
            </code>
            <button
              className="rounded-md border border-brand-200 bg-white px-3 py-1.5 text-body-xs font-bold text-brand-700 hover:bg-brand-50"
              onClick={() => void navigator.clipboard.writeText(reset.password)}
              type="button"
            >
              Копировать
            </button>
            <button
              className="text-body-xs font-bold text-ink-500 hover:text-ink-800"
              onClick={() => setReset(null)}
              type="button"
            >
              Скрыть
            </button>
          </p>
        </div>
      )}
      {isLoading ? (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем студентов…
        </p>
      ) : students.length === 0 && !error ? (
        <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          Пока нет зарегистрированных студентов.
        </p>
      ) : (
        <div className="mt-6 overflow-x-auto">
          <table className="w-full min-w-160 text-left">
            <thead>
              <tr className="border-b border-(--color-border) text-label font-bold uppercase text-ink-400">
                <th className="pb-3">Студент</th>
                <th className="pb-3">Учебная группа</th>
                <th className="pb-3">Группа проекта</th>
                <th className="pb-3">Направление</th>
                <th className="pb-3" />
              </tr>
            </thead>
            <tbody>
              {students.map((student) => (
                <tr
                  className="border-b border-(--color-border) last:border-0"
                  key={student.id}
                >
                  <td className="py-4">
                    <p className="text-body-sm font-bold text-ink-800">
                      {student.name}
                    </p>
                    <p className="mt-1 text-body-xs text-ink-500">
                      {student.email}
                    </p>
                  </td>
                  <td className="py-4 text-body-sm text-ink-600">
                    {student.studyGroup || "Не указана"}
                  </td>
                  <td className="py-4 text-body-sm text-ink-600">
                    {student.groupName || "Не назначена"}
                  </td>
                  <td className="py-4 text-body-sm text-ink-600">
                    {student.direction || "Не указано"}
                  </td>
                  <td className="py-4 text-right">
                    <button
                      className="rounded-md px-3 py-2 text-body-xs font-bold text-ink-500 hover:bg-ink-50 hover:text-ink-900"
                      onClick={() => void resetPassword(student)}
                      type="button"
                    >
                      Сбросить пароль
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
