import { useEffect, useMemo, useState } from "react";
import {
  formatScore,
  journalColumns,
  MAX_SCORE,
  MIN_SCORE,
  toScoreMap,
  type GroupJournal,
  type JournalGroup,
  type JournalScore,
} from "../../../../entities/journal/model/types";
import { journalTable } from "../../../../entities/journal/model/export";
import { api } from "../../../../shared/api/client";
import { downloadCsv, downloadXlsx } from "../../../../shared/lib/exportTable";
import { followLink } from "../../../../shared/lib/router";
import { useApiData } from "../../../../shared/lib/useApiData";
import { Icon } from "../../../../shared/ui/Icon";
import { useSemester } from "../../../../entities/semester/model/useSemester";
import { journalPath } from "../../model/routes";
import { GradeCell } from "./GradeCell";

const cardClass =
  "rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8";

const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "Неизвестная ошибка";

export function JournalPage({ path }: { path: string }) {
  const groupId = path.match(/^\/dashboard\/journal\/([^/]+)\/?$/)?.[1];
  return groupId ? (
    <GroupJournalView groupId={decodeURIComponent(groupId)} key={groupId} />
  ) : (
    <GroupList />
  );
}

// ---------- список групп ----------

function GroupList() {
  const { data: groups, error, loading } =
    useApiData<JournalGroup[]>("/api/journal/groups");

  return (
    <section className={cardClass} aria-labelledby="teacher-journal-title">
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Успеваемость
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="teacher-journal-title"
      >
        Журнал
      </h1>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Выберите учебную группу, чтобы открыть её журнал и выставить оценки.
      </p>

      {loading && (
        <p className="mt-8 text-body-sm text-ink-500" role="status">
          Загружаем группы…
        </p>
      )}
      {error && (
        <p className="mt-8 text-body-sm text-red-600" role="alert">
          Не удалось загрузить группы: {error}
        </p>
      )}
      {groups && groups.length === 0 && (
        <p className="mt-8 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          Учебных групп пока нет. Сформируйте их в разделе «Учебные группы».
        </p>
      )}
      {groups && groups.length > 0 && (
        <ul className="mt-8 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {groups.map((group) => {
            const href = `${journalPath}/${encodeURIComponent(group.id)}`;
            return (
              <li key={group.id}>
                <a
                  className="group flex h-full flex-col justify-between rounded-lg border border-(--color-border) p-5 transition-shadow hover:shadow-(--shadow-card)"
                  href={href}
                  onClick={(event) => followLink(event, href)}
                >
                  <div className="flex items-start justify-between gap-3">
                    <span className="flex size-10 items-center justify-center rounded-md bg-brand-50 text-brand-600">
                      <Icon name="users" className="size-5" />
                    </span>
                    <Icon
                      name="arrow"
                      className="size-4 text-ink-300 transition-colors group-hover:text-brand-600"
                    />
                  </div>
                  <div className="mt-4">
                    <h2 className="text-body-md font-bold text-ink-900">
                      {group.name}
                    </h2>
                    <p className="mt-1 text-body-xs text-ink-500">
                      {studentsLabel(group.studentCount)}
                    </p>
                  </div>
                </a>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

function studentsLabel(count: number) {
  const mod10 = count % 10;
  const mod100 = count % 100;
  const word =
    mod10 === 1 && mod100 !== 11
      ? "студент"
      : mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)
        ? "студента"
        : "студентов";
  return `${count} ${word}`;
}

// ---------- журнал группы ----------

const gradeKey = (studentId: string, slot: string) => `${studentId}:${slot}`;

function GroupJournalView({ groupId }: { groupId: string }) {
  const { data: semester } = useSemester();
  const currentSlot =
    semester?.status === "active" ? `w${semester.week}` : null;
  const [journal, setJournal] = useState<GroupJournal | null>(null);
  const [loadError, setLoadError] = useState("");
  const [actionError, setActionError] = useState("");

  useEffect(() => {
    let active = true;
    api<GroupJournal>(`/api/journal/groups/${encodeURIComponent(groupId)}`)
      .then((data) => {
        if (active) setJournal(data);
      })
      .catch((error: unknown) => {
        if (active) setLoadError(errorText(error));
      });
    return () => {
      active = false;
    };
  }, [groupId]);

  // Оценки по студентам: studentId → (ячейка → балл).
  const scoresByStudent = useMemo(() => {
    const grouped = new Map<string, JournalScore[]>();
    for (const score of journal?.scores ?? []) {
      const list = grouped.get(score.studentId) ?? [];
      list.push(score);
      grouped.set(score.studentId, list);
    }
    return new Map(
      [...grouped].map(([studentId, list]) => [studentId, toScoreMap(list)]),
    );
  }, [journal]);

  const [exportError, setExportError] = useState("");
  const exportJournal = async (format: "csv" | "xlsx") => {
    if (!journal) return;
    setExportError("");
    const table = journalTable(journal.students, scoresByStudent);
    const name = `Журнал ${journal.group.name} ${new Date().toISOString().slice(0, 10)}`;
    try {
      if (format === "csv") downloadCsv(table, name);
      else await downloadXlsx(table, name, journal.group.name);
    } catch {
      setExportError("Не удалось сформировать файл.");
    }
  };

  // Сначала оценка уходит на сервер, и только потом попадает в таблицу.
  const setScore = async (
    studentId: string,
    slot: string,
    score: number | null,
  ): Promise<boolean> => {
    setActionError("");
    try {
      await api("/api/journal/scores", {
        method: "PUT",
        body: { studentId, slot, score },
      });
    } catch (error) {
      setActionError(errorText(error));
      return false;
    }
    setJournal((current) => {
      if (!current) return current;
      const rest = current.scores.filter(
        (item) => gradeKey(item.studentId, item.slot) !== gradeKey(studentId, slot),
      );
      return {
        ...current,
        scores: score === null ? rest : [...rest, { studentId, slot, score }],
      };
    });
    return true;
  };

  return (
    <section className={cardClass} aria-labelledby="teacher-journal-title">
      <a
        className="inline-flex items-center gap-2 text-body-sm font-semibold text-brand-700 hover:text-brand-900"
        href={journalPath}
        onClick={(event) => followLink(event, journalPath)}
      >
        <Icon name="arrow" className="size-4 rotate-180" />
        Все группы
      </a>
      <p className="mt-5 text-label font-bold uppercase tracking-wider text-brand-600">
        Журнал группы
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="teacher-journal-title"
      >
        {journal ? journal.group.name : "Журнал"}
      </h1>
      <p className="mt-2 max-w-3xl text-body-md text-ink-600">
        Введите баллы от {MIN_SCORE} до {MAX_SCORE}. Оценка сохраняется, когда
        вы покидаете ячейку или нажимаете Enter; пустая ячейка снимает оценку.
        Рейтинг = недели 60% + РК 40%, итоговая = рейтинг 1 30% + рейтинг 2
        30% + экзамен 40%.
      </p>

      {journal && journal.students.length > 0 && (
        <div className="mt-5 flex flex-wrap items-center gap-3">
          <span className="text-body-sm font-semibold text-ink-700">
            Скачать отчёт:
          </span>
          <button
            className="rounded-md border border-brand-200 bg-white px-4 py-2 text-body-sm font-bold text-brand-700 hover:bg-brand-50"
            onClick={() => void exportJournal("xlsx")}
            type="button"
          >
            Excel (.xlsx)
          </button>
          <button
            className="rounded-md border border-brand-200 bg-white px-4 py-2 text-body-sm font-bold text-brand-700 hover:bg-brand-50"
            onClick={() => void exportJournal("csv")}
            type="button"
          >
            CSV
          </button>
          {exportError && (
            <span className="text-body-sm text-red-600" role="alert">
              {exportError}
            </span>
          )}
        </div>
      )}

      {(loadError || actionError) && (
        <p
          className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
          role="alert"
        >
          {loadError ? `Не удалось загрузить журнал: ${loadError}` : actionError}
        </p>
      )}

      {!journal && !loadError && (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем журнал…
        </p>
      )}
      {journal && journal.students.length === 0 && (
        <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          В этой группе пока нет студентов. Добавьте их в разделе «Учебные группы».
        </p>
      )}
      {journal && journal.students.length > 0 && (
        <div className="mt-6 overflow-x-auto">
          <table className="w-full border-separate border-spacing-0 text-left">
            <thead>
              <tr className="text-label font-bold uppercase text-ink-400">
                <th
                  className="sticky left-0 z-10 min-w-48 border-b border-(--color-border) bg-white pb-3 pr-4 align-bottom"
                  rowSpan={2}
                >
                  Студент
                </th>
                <th
                  className="border-x border-t border-(--color-border) bg-ink-50 px-2 py-2 text-center"
                  colSpan={10}
                >
                  1 рейтинг · недели 1–8
                </th>
                <th
                  className="border-r border-t border-(--color-border) bg-ink-50 px-2 py-2 text-center"
                  colSpan={9}
                >
                  2 рейтинг · недели 9–15
                </th>
                <th
                  className="min-w-20 border-b border-(--color-border) px-2 pb-3 text-center align-bottom"
                  rowSpan={2}
                >
                  Экзамен
                </th>
                <th
                  className="min-w-20 border-b border-(--color-border) px-2 pb-3 text-center align-bottom"
                  rowSpan={2}
                >
                  Итоговая
                </th>
              </tr>
              <tr className="text-label font-bold uppercase text-ink-400">
                {journalColumns
                  .filter((column) => column.group === "rating1" || column.group === "rating2")
                  .map((column) => (
                    <th
                      className={`border-b border-(--color-border) px-1 py-2 text-center align-bottom ${column.compute ? "min-w-24 bg-brand-50 text-brand-700" : column.control ? "min-w-16 bg-warning-50 text-warning-600" : column.slot === currentSlot ? "min-w-16 rounded-t-md bg-brand-600 text-white" : "min-w-16"}`}
                      key={column.id}
                      title={column.slot === currentSlot ? "Текущая учебная неделя" : undefined}
                    >
                      {column.header}
                    </th>
                  ))}
              </tr>
            </thead>
            <tbody>
              {journal.students.map((student) => {
                const scores = scoresByStudent.get(student.id) ?? new Map();
                return (
                  <tr key={student.id}>
                    <th
                      className="sticky left-0 z-10 border-b border-(--color-border) bg-white py-2 pr-4 text-body-sm font-semibold text-ink-800"
                      scope="row"
                    >
                      {student.name}
                    </th>
                    {journalColumns.map((column) =>
                      column.compute ? (
                        <td
                          className={`border-b border-(--color-border) px-2 py-2 text-center text-body-sm font-bold tabular-nums ${column.group === "final" ? "bg-brand-600 text-white" : "bg-brand-50 text-brand-700"}`}
                          key={column.id}
                        >
                          {formatScore(column.compute(scores))}
                        </td>
                      ) : (
                        <td
                          className={`border-b border-(--color-border) px-1 py-2 text-center ${column.control ? "bg-warning-50/70" : column.slot === currentSlot ? "bg-brand-50" : ""}`}
                          key={column.id}
                        >
                          <GradeCell
                            key={String(scores.get(column.slot!) ?? "")}
                            label={`${student.name}: ${column.label}`}
                            value={scores.get(column.slot!)}
                            onCommit={(next) =>
                              setScore(student.id, column.slot!, next)
                            }
                          />
                        </td>
                      ),
                    )}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
