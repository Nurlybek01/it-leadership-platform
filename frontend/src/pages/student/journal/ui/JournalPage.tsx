import {
  finalScore,
  formatScore,
  journalColumns,
  rating1,
  rating2,
  toScoreMap,
  type ColumnGroup,
  type MyScore,
} from "../../../../entities/journal/model/types";
import { useSemester } from "../../../../entities/semester/model/useSemester";
import { useApiData } from "../../../../shared/lib/useApiData";

const sections: { group: ColumnGroup[]; title: string }[] = [
  { group: ["rating1"], title: "1 рейтинг · недели 1–8" },
  { group: ["rating2"], title: "2 рейтинг · недели 9–15" },
  { group: ["exam", "final"], title: "Экзамен и итог" },
];

export function JournalPage() {
  const { data, error, loading } = useApiData<MyScore[]>("/api/journal/my");
  const scores = toScoreMap(data ?? []);
  const { data: semester } = useSemester();
  const currentSlot =
    semester?.status === "active" ? `w${semester.week}` : null;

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
        Ваши оценки по неделям, рубежным контролям и экзамену. Баллы — от 0 до
        100; средние и итоговая считаются автоматически.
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

      {data && (
        <>
          <div className="mt-8 grid gap-4 md:grid-cols-3">
            <Stat color="bg-brand-500" label="Рейтинг 1" value={rating1(scores)} />
            <Stat color="bg-accent-500" label="Рейтинг 2" value={rating2(scores)} />
            <Stat color="bg-success-500" label="Итоговая оценка" value={finalScore(scores)} />
          </div>

          <div className="mt-6 space-y-6">
            {sections.map((section) => (
              <div key={section.title}>
                <h2 className="text-body-md font-bold text-ink-900">
                  {section.title}
                </h2>
                <table className="mt-2 w-full text-left">
                  <tbody>
                    {journalColumns
                      .filter((column) => section.group.includes(column.group))
                      .map((column) => {
                        const value = column.compute
                          ? column.compute(scores)
                          : scores.get(column.slot!);
                        return (
                          <tr
                            className={`border-b border-(--color-border) last:border-0 ${column.compute ? "bg-brand-50/60" : column.control ? "bg-warning-50/70" : column.slot === currentSlot ? "bg-brand-50" : ""}`}
                            key={column.id}
                          >
                            <td
                              className={`py-2.5 pl-2 pr-4 text-body-sm ${column.compute ? "font-bold text-brand-700" : "font-semibold text-ink-700"}`}
                            >
                              {column.label}
                              {column.slot === currentSlot && (
                                <span className="ml-2 rounded-pill bg-brand-600 px-2 py-0.5 text-[10px] font-bold text-white">
                                  сейчас
                                </span>
                              )}
                            </td>
                            <td className="py-2.5 pr-2 text-right text-body-sm font-bold tabular-nums text-ink-900">
                              {value === undefined || value === null ? (
                                <span className="font-semibold text-ink-400">—</span>
                              ) : (
                                formatScore(value)
                              )}
                            </td>
                          </tr>
                        );
                      })}
                  </tbody>
                </table>
              </div>
            ))}
          </div>
        </>
      )}
    </section>
  );
}

function Stat({
  label,
  value,
  color,
}: {
  label: string;
  value: number | null;
  color: string;
}) {
  return (
    <article className="rounded-xl border border-(--color-border) bg-white p-5 shadow-(--shadow-card)">
      <div className={`size-2.5 rounded-full ${color}`} />
      <p className="mt-5 text-data-xl font-bold text-ink-950">
        {formatScore(value)}
      </p>
      <p className="mt-1 text-body-sm text-ink-500">{label}</p>
    </article>
  );
}
