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
  return (
    <section className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">
            Все аккаунты студентов
          </p>
          <h2 className="mt-2 text-heading-lg font-bold text-ink-950">
            Студенты
          </h2>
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
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
