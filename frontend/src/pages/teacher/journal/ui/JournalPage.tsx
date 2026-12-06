import { useEffect, useMemo, useRef, useState } from "react";
import {
  averageScore,
  formatAverage,
  MAX_SCORE,
  MIN_SCORE,
  type Journal,
  type JournalColumn,
} from "../../../../entities/journal/model/types";
import { api } from "../../../../shared/api/client";
import { useTeacherStudents } from "../../model/teacherStore";

const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "Неизвестная ошибка";

const ALL_GROUPS = "all";
const NO_GROUP = "none";
const MAX_TITLE_LEN = 80;

const gradeKey = (studentId: string, columnId: string) =>
  `${studentId}:${columnId}`;

export function JournalPage() {
  const { students, studentsError, studentsLoading } = useTeacherStudents();
  const [journal, setJournal] = useState<Journal | null>(null);
  const [loadError, setLoadError] = useState("");
  const [actionError, setActionError] = useState("");
  const [groupFilter, setGroupFilter] = useState(ALL_GROUPS);
  const [newTitle, setNewTitle] = useState("");

  useEffect(() => {
    let active = true;
    api<Journal>("/api/journal")
      .then((data) => {
        if (active) setJournal(data);
      })
      .catch((error: unknown) => {
        if (active) setLoadError(errorText(error));
      });
    return () => {
      active = false;
    };
  }, []);

  const scores = useMemo(() => {
    const map = new Map<string, number>();
    for (const grade of journal?.grades ?? [])
      map.set(gradeKey(grade.studentId, grade.columnId), grade.score);
    return map;
  }, [journal]);

  const groups = useMemo(() => {
    const byId = new Map<string, string>();
    for (const student of students)
      if (student.groupId) byId.set(student.groupId, student.groupName ?? "");
    return [...byId].sort((a, b) => a[1].localeCompare(b[1], "ru"));
  }, [students]);

  const visibleStudents = students.filter((student) => {
    if (groupFilter === ALL_GROUPS) return true;
    if (groupFilter === NO_GROUP) return !student.groupId;
    return student.groupId === groupFilter;
  });

  // Все изменения сначала уходят на сервер и только потом попадают в таблицу.
  const run = async (action: () => Promise<void>): Promise<boolean> => {
    setActionError("");
    try {
      await action();
      return true;
    } catch (error) {
      setActionError(errorText(error));
      return false;
    }
  };

  const addColumn = (event: React.FormEvent) => {
    event.preventDefault();
    const title = newTitle.trim();
    if (!title) return;
    void run(async () => {
      const column = await api<JournalColumn>("/api/journal/columns", {
        method: "POST",
        body: { title },
      });
      setJournal((current) =>
        current && { ...current, columns: [...current.columns, column] },
      );
      setNewTitle("");
    });
  };

  const renameColumn = (column: JournalColumn) => {
    const title = window.prompt("Новое название колонки", column.title)?.trim();
    if (!title || title === column.title) return;
    void run(async () => {
      const updated = await api<JournalColumn>(
        `/api/journal/columns/${column.id}`,
        { method: "PUT", body: { title } },
      );
      setJournal((current) =>
        current && {
          ...current,
          columns: current.columns.map((item) =>
            item.id === updated.id ? updated : item,
          ),
        },
      );
    });
  };

  const deleteColumn = (column: JournalColumn) => {
    if (
      !window.confirm(
        `Удалить колонку «${column.title}» вместе со всеми оценками?`,
      )
    )
      return;
    void run(async () => {
      await api(`/api/journal/columns/${column.id}`, { method: "DELETE" });
      setJournal((current) =>
        current && {
          columns: current.columns.filter((item) => item.id !== column.id),
          grades: current.grades.filter((grade) => grade.columnId !== column.id),
        },
      );
    });
  };

  const setGrade = (
    columnId: string,
    studentId: string,
    score: number | null,
  ) =>
    run(async () => {
      await api("/api/journal/grades", {
        method: "PUT",
        body: { columnId, studentId, score },
      });
      setJournal((current) => {
        if (!current) return current;
        const rest = current.grades.filter(
          (grade) =>
            !(grade.columnId === columnId && grade.studentId === studentId),
        );
        return {
          ...current,
          grades: score === null ? rest : [...rest, { columnId, studentId, score }],
        };
      });
    });

  const columns = journal?.columns ?? [];

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="teacher-journal-title"
    >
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
        Заведите колонки (работы, занятия, контрольные) и выставьте студентам
        баллы от {MIN_SCORE} до {MAX_SCORE}. Оценка сохраняется, когда вы
        покидаете ячейку или нажимаете Enter; пустая ячейка снимает оценку.
      </p>

      <div className="mt-6 flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <form className="flex gap-2" onSubmit={addColumn}>
          <label className="sr-only" htmlFor="journal-new-column">
            Название новой колонки
          </label>
          <input
            className="w-64 max-w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            id="journal-new-column"
            maxLength={MAX_TITLE_LEN}
            placeholder="Новая колонка, например «Лаб. 1»"
            value={newTitle}
            onChange={(event) => setNewTitle(event.target.value)}
          />
          <button
            className="rounded-md bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700 disabled:opacity-50"
            disabled={!newTitle.trim() || !journal}
            type="submit"
          >
            Добавить
          </button>
        </form>
        <label className="text-body-xs font-semibold text-ink-600">
          Учебная группа
          <select
            className="mt-1 block w-full rounded-md border border-(--color-border) bg-white px-3 py-2.5 text-body-sm font-normal text-ink-800 outline-none focus:border-brand-500 lg:w-60"
            value={groupFilter}
            onChange={(event) => setGroupFilter(event.target.value)}
          >
            <option value={ALL_GROUPS}>Все студенты</option>
            {groups.map(([id, name]) => (
              <option key={id} value={id}>
                {name}
              </option>
            ))}
            <option value={NO_GROUP}>Без группы</option>
          </select>
        </label>
      </div>

      {(loadError || studentsError || actionError) && (
        <p
          className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
          role="alert"
        >
          {loadError
            ? `Не удалось загрузить журнал: ${loadError}`
            : studentsError
              ? `Не удалось загрузить студентов: ${studentsError}`
              : actionError}
        </p>
      )}

      {!journal && !loadError ? (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем журнал…
        </p>
      ) : studentsLoading ? (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем студентов…
        </p>
      ) : journal && visibleStudents.length === 0 ? (
        <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          {students.length === 0
            ? "Пока нет зарегистрированных студентов."
            : "В выбранной группе нет студентов."}
        </p>
      ) : (
        journal && (
          <div className="mt-6 overflow-x-auto">
            <table className="w-full text-left">
              <thead>
                <tr className="border-b border-(--color-border) align-bottom text-label font-bold uppercase text-ink-400">
                  <th className="sticky left-0 min-w-48 bg-white pb-3 pr-4">
                    Студент
                  </th>
                  {columns.map((column) => (
                    <th className="min-w-28 px-2 pb-3 text-center" key={column.id}>
                      <div className="flex items-center justify-center gap-1">
                        <span
                          className="max-w-32 truncate normal-case text-ink-700"
                          title={column.title}
                        >
                          {column.title}
                        </span>
                        <button
                          aria-label={`Переименовать колонку «${column.title}»`}
                          className="rounded px-1 text-ink-400 hover:text-brand-600"
                          title="Переименовать"
                          type="button"
                          onClick={() => renameColumn(column)}
                        >
                          ✎
                        </button>
                        <button
                          aria-label={`Удалить колонку «${column.title}»`}
                          className="rounded px-1 text-ink-400 hover:text-red-600"
                          title="Удалить"
                          type="button"
                          onClick={() => deleteColumn(column)}
                        >
                          ×
                        </button>
                      </div>
                    </th>
                  ))}
                  <th className="min-w-24 pb-3 pl-2 text-right">Средний балл</th>
                </tr>
              </thead>
              <tbody>
                {visibleStudents.map((student) => {
                  const own = columns.flatMap((column) => {
                    const score = scores.get(gradeKey(student.id, column.id));
                    return score === undefined ? [] : [score];
                  });
                  return (
                    <tr
                      className="border-b border-(--color-border) last:border-0"
                      key={student.id}
                    >
                      <th
                        className="sticky left-0 bg-white py-2 pr-4 text-body-sm font-semibold text-ink-800"
                        scope="row"
                      >
                        {student.name}
                        {student.groupName && (
                          <span className="block text-body-xs font-normal text-ink-400">
                            {student.groupName}
                          </span>
                        )}
                      </th>
                      {columns.map((column) => {
                        const score = scores.get(gradeKey(student.id, column.id));
                        return (
                          <td className="px-2 py-2 text-center" key={column.id}>
                            <GradeCell
                              key={`${score ?? ""}`}
                              label={`${student.name}: ${column.title}`}
                              value={score}
                              onCommit={(next) =>
                                setGrade(column.id, student.id, next)
                              }
                            />
                          </td>
                        );
                      })}
                      <td className="py-2 pl-2 text-right text-body-sm font-bold tabular-nums text-ink-900">
                        {formatAverage(averageScore(own))}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
            {columns.length === 0 && (
              <p className="mt-4 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
                Колонок пока нет — добавьте первую выше.
              </p>
            )}
          </div>
        )
      )}
    </section>
  );
}

// Поле оценки. Компонент пересоздаётся (через key), когда сохранённое значение
// меняется, поэтому локальный текст всегда начинается с актуальной оценки.
function GradeCell({
  value,
  label,
  onCommit,
}: {
  value: number | undefined;
  label: string;
  onCommit: (score: number | null) => Promise<boolean>;
}) {
  const initial = value === undefined ? "" : String(value);
  const [text, setText] = useState(initial);
  const [invalid, setInvalid] = useState(false);
  // Escape отменяет ввод: blur срабатывает раньше перерисовки, поэтому нужен флаг, а не state.
  const cancelled = useRef(false);

  const commit = async () => {
    if (cancelled.current) {
      cancelled.current = false;
      setText(initial);
      setInvalid(false);
      return;
    }
    const trimmed = text.trim();
    if (trimmed === initial) {
      setText(initial);
      setInvalid(false);
      return;
    }
    const next = trimmed === "" ? null : /^\d{1,3}$/.test(trimmed) ? Number(trimmed) : NaN;
    if (next !== null && (Number.isNaN(next) || next < MIN_SCORE || next > MAX_SCORE)) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    if (!(await onCommit(next))) setText(initial);
  };

  return (
    <input
      aria-invalid={invalid}
      aria-label={label}
      className={`w-16 rounded-md border px-2 py-1.5 text-center text-body-sm tabular-nums outline-none focus:border-brand-500 ${invalid ? "border-red-400 bg-red-50" : "border-(--color-border)"}`}
      inputMode="numeric"
      placeholder="—"
      title={invalid ? `Введите целое число от ${MIN_SCORE} до ${MAX_SCORE}` : undefined}
      value={text}
      onBlur={() => void commit()}
      onChange={(event) => {
        setText(event.target.value);
        setInvalid(false);
      }}
      onKeyDown={(event) => {
        if (event.key === "Enter") event.currentTarget.blur();
        if (event.key === "Escape") {
          cancelled.current = true;
          event.currentTarget.blur();
        }
      }}
    />
  );
}
