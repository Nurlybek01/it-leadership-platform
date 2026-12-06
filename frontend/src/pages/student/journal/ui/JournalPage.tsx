import {
  averageScore,
  formatAverage,
  MAX_SCORE,
  type MyGrade,
} from "../../../../entities/journal/model/types";
import { useApiData } from "../../../../shared/lib/useApiData";

export function JournalPage() {
  const { data: grades, error, loading } = useApiData<MyGrade[]>("/api/journal/my");
  const scores = (grades ?? []).flatMap((grade) =>
    grade.score === null ? [] : [grade.score],
  );

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="student-journal-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Раздел студента
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-journal-title"
      >
        Журнал
      </h1>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Ваши оценки, которые выставил преподаватель. Шкала — от 0 до {MAX_SCORE} баллов.
      </p>

      {loading && (
        <p className="mt-8 text-body-sm text-ink-500" role="status">
          Загружаем журнал…
        </p>
      )}
      {error && (
        <p className="mt-8 text-body-sm text-red-600" role="alert">
          Не удалось загрузить журнал: {error}
        </p>
      )}
      {grades && grades.length === 0 && (
        <p className="mt-8 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          Преподаватель пока не завёл записи в журнале.
        </p>
      )}
      {grades && grades.length > 0 && (
        <>
          <div className="mt-8 grid gap-4 sm:grid-cols-2">
            <article className="rounded-xl border border-(--color-border) bg-white p-5 shadow-(--shadow-card)">
              <div className="size-2.5 rounded-full bg-brand-500" />
              <p className="mt-5 text-data-xl font-bold text-ink-950">
                {formatAverage(averageScore(scores))}
              </p>
              <p className="mt-1 text-body-sm text-ink-500">Средний балл</p>
            </article>
            <article className="rounded-xl border border-(--color-border) bg-white p-5 shadow-(--shadow-card)">
              <div className="size-2.5 rounded-full bg-success-500" />
              <p className="mt-5 text-data-xl font-bold text-ink-950">
                {scores.length} / {grades.length}
              </p>
              <p className="mt-1 text-body-sm text-ink-500">Оценок получено</p>
            </article>
          </div>

          <div className="mt-6 overflow-x-auto">
            <table className="w-full min-w-80 text-left">
              <thead>
                <tr className="border-b border-(--color-border) text-label font-bold uppercase text-ink-400">
                  <th className="pb-3">Работа</th>
                  <th className="pb-3 text-right">Оценка</th>
                </tr>
              </thead>
              <tbody>
                {grades.map((grade) => (
                  <tr
                    className="border-b border-(--color-border) last:border-0"
                    key={grade.columnId}
                  >
                    <td className="py-3 pr-4 text-body-sm font-semibold text-ink-800">
                      {grade.title}
                    </td>
                    <td className="py-3 text-right text-body-sm font-bold tabular-nums text-ink-900">
                      {grade.score === null ? (
                        <span className="font-semibold text-ink-400">—</span>
                      ) : (
                        `${grade.score} / ${MAX_SCORE}`
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </section>
  );
}
