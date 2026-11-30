import { students, type Student } from "../../model/teacherStore";

export function StudentsPage() {
  return <StudentsPanel students={students} />;
}

function StudentsPanel({ students }: { students: Student[] }) {
  return (
    <section className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">
            Группа курса
          </p>
          <h2 className="mt-2 text-heading-lg font-bold text-ink-950">
            Студенты
          </h2>
        </div>
        <span className="rounded-pill bg-brand-50 px-3 py-1.5 text-body-xs font-bold text-brand-700">
          32 участника
        </span>
      </div>
      <div className="mt-6 overflow-x-auto">
        <table className="w-full min-w-160 text-left">
          <thead>
            <tr className="border-b border-(--color-border) text-label font-bold uppercase text-ink-400">
              <th className="pb-3">Студент</th>
              <th className="pb-3">Прогресс</th>
              <th className="pb-3">GitHub-профиль</th>
              <th className="pb-3">Действие</th>
            </tr>
          </thead>
          <tbody>
            {students.map((student) => (
              <tr
                className="border-b border-(--color-border) last:border-0"
                key={student.email}
              >
                <td className="py-4">
                  <p className="text-body-sm font-bold text-ink-800">
                    {student.name}
                  </p>
                  <p className="mt-1 text-body-xs text-ink-500">
                    {student.email}
                  </p>
                </td>
                <td className="py-4">
                  <div className="flex items-center gap-3">
                    <div className="h-2 w-24 overflow-hidden rounded-pill bg-ink-100">
                      <div
                        className="h-full rounded-pill bg-brand-500"
                        style={{ width: `${student.progress}%` }}
                      />
                    </div>
                    <span className="text-body-xs font-bold text-ink-600">
                      {student.progress}%
                    </span>
                  </div>
                </td>
                <td className="py-4 text-body-sm">
                  {student.github ? (
                    <span className="font-semibold text-ink-700">
                      @{student.github}
                    </span>
                  ) : (
                    <span className="text-ink-400">Не привязан</span>
                  )}
                </td>
                <td className="py-4">
                  <button className="text-body-xs font-bold text-brand-600 hover:text-brand-700">
                    {student.github ? "Открыть профиль" : "Пригласить"}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-5 rounded-lg bg-ink-50 p-3 text-body-xs text-ink-500">
        Привязка GitHub-профилей будет доступна после подключения интеграции.
      </p>
    </section>
  );
}
