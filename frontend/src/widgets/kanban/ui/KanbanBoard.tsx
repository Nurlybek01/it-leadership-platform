import { useState } from "react";
import { Modal } from "../../../shared/ui/Modal";

export type Priority = "Низкий" | "Средний" | "Высокий";

export type Card = {
  id: string;
  title: string;
  description: string;
  priority: Priority;
  assignee: string;
};

export type Column = {
  id: string;
  title: string;
  accent: string;
  cards: Card[];
};

const priorityStyles: Record<Priority, string> = {
  Низкий: "bg-ink-100 text-ink-600",
  Средний: "bg-warning-100 text-warning-600",
  Высокий: "bg-danger-50 text-danger-600",
};

export function KanbanBoard({
  initialColumns,
  title = "Kanban-доска",
  eyebrow = "Планирование",
  defaultAssignee = "Я",
  onChange,
  readOnly = false,
  embedded = false,
}: {
  initialColumns: Column[];
  title?: string;
  eyebrow?: string;
  defaultAssignee?: string;
  /** Вызывается после каждого изменения доски пользователем. */
  onChange?: (columns: Column[]) => void;
  /** Только просмотр: без перетаскивания, добавления и удаления. */
  readOnly?: boolean;
  /** Без собственной рамки и заголовка, для вставки в другую карточку. */
  embedded?: boolean;
}) {
  const [columns, setColumns] = useState(initialColumns);
  const update = (change: (current: Column[]) => Column[]) => {
    if (readOnly) return;
    const next = change(columns);
    if (next === columns) return;
    setColumns(next);
    onChange?.(next);
  };
  const [dragging, setDragging] = useState<{ cardId: string; from: string } | null>(null);
  const [overColumn, setOverColumn] = useState<string | null>(null);
  const [addTo, setAddTo] = useState<string | null>(null);
  const [isColumnFormOpen, setColumnFormOpen] = useState(false);

  const moveCard = (cardId: string, from: string, to: string) => {
    if (from === to) return;
    update((current) => {
      const card = current
        .find((column) => column.id === from)
        ?.cards.find((item) => item.id === cardId);
      if (!card) return current;
      return current.map((column) => {
        if (column.id === from) {
          return { ...column, cards: column.cards.filter((item) => item.id !== cardId) };
        }
        if (column.id === to) return { ...column, cards: [...column.cards, card] };
        return column;
      });
    });
  };

  const addCard = (columnId: string, data: Omit<Card, "id">) => {
    update((current) =>
      current.map((column) =>
        column.id === columnId
          ? { ...column, cards: [...column.cards, { ...data, id: `c${Date.now()}` }] }
          : column,
      ),
    );
    setAddTo(null);
  };

  const removeCard = (columnId: string, cardId: string) =>
    update((current) =>
      current.map((column) =>
        column.id === columnId
          ? { ...column, cards: column.cards.filter((item) => item.id !== cardId) }
          : column,
      ),
    );

  const addColumn = (title: string) => {
    update((current) => [
      ...current,
      { id: `col${Date.now()}`, title, accent: "bg-brand-300", cards: [] },
    ]);
    setColumnFormOpen(false);
  };

  const removeColumn = (columnId: string) =>
    update((current) => current.filter((column) => column.id !== columnId));

  const totalCards = columns.reduce((sum, column) => sum + column.cards.length, 0);

  return (
    <section
      className={
        embedded
          ? ""
          : "rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      }
    >
      {embedded ? (
        <p className="text-body-xs text-ink-500">
          {totalCards} карточек · только просмотр
        </p>
      ) : (
        <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
          <div>
            <p className="text-label font-bold uppercase tracking-wider text-brand-600">
              {eyebrow}
            </p>
            <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">
              {title}
            </h1>
            <p className="mt-2 max-w-2xl text-body-md text-ink-600">
              {totalCards} карточек
              {readOnly ? "" : " · перетаскивайте карточки между колонками"}
            </p>
          </div>
          {!readOnly && (
            <button
              className="rounded-md border border-brand-200 bg-white px-4 py-2.5 text-body-sm font-bold text-brand-700 hover:border-brand-400"
              onClick={() => setColumnFormOpen(true)}
            >
              + Колонка
            </button>
          )}
        </div>
      )}

      <div className={`${embedded ? "mt-2 max-h-96 overflow-y-auto" : "mt-6"} flex gap-4 overflow-x-auto pb-2`}>
        {columns.map((column, columnIndex) => (
          <div
            className={`flex w-72 shrink-0 flex-col rounded-lg border p-3 transition-colors ${overColumn === column.id ? "border-brand-400 bg-brand-50" : "border-(--color-border) bg-ink-50"}`}
            key={column.id}
            onDragOver={(event) => {
              if (readOnly) return;
              event.preventDefault();
              setOverColumn(column.id);
            }}
            onDragLeave={() => setOverColumn(null)}
            onDrop={() => {
              if (dragging) moveCard(dragging.cardId, dragging.from, column.id);
              setDragging(null);
              setOverColumn(null);
            }}
          >
            <div className="flex items-center gap-2 px-1">
              <span className={`size-2.5 rounded-full ${column.accent}`} />
              <h3 className="flex-1 text-body-sm font-bold text-ink-800">
                {column.title}
              </h3>
              <span className="rounded-pill bg-white px-2 py-0.5 text-[10px] font-bold text-ink-500">
                {column.cards.length}
              </span>
              {!readOnly && (
                <button
                  className="text-body-xs text-ink-400 hover:text-danger-600"
                  aria-label={`Удалить колонку ${column.title}`}
                  onClick={() => removeColumn(column.id)}
                >
                  ✕
                </button>
              )}
            </div>

            <div className="mt-3 flex min-h-16 flex-1 flex-col gap-3">
              {column.cards.map((card) => (
                <article
                  className={`${readOnly ? "" : "cursor-grab active:cursor-grabbing"} rounded-lg border border-(--color-border) bg-white p-3 shadow-(--shadow-card) ${dragging?.cardId === card.id ? "opacity-40" : ""}`}
                  draggable={!readOnly}
                  key={card.id}
                  onDragStart={() => setDragging({ cardId: card.id, from: column.id })}
                  onDragEnd={() => {
                    setDragging(null);
                    setOverColumn(null);
                  }}
                >
                  <div className="flex items-start justify-between gap-2">
                    <p className="text-body-sm font-bold text-ink-900">
                      {card.title}
                    </p>
                    {!readOnly && (
                      <button
                        className="text-body-xs text-ink-300 hover:text-danger-600"
                        aria-label={`Удалить карточку ${card.title}`}
                        onClick={() => removeCard(column.id, card.id)}
                      >
                        ✕
                      </button>
                    )}
                  </div>
                  {card.description && (
                    <p className="mt-1.5 text-body-xs text-ink-500">
                      {card.description}
                    </p>
                  )}
                  <div className="mt-3 flex items-center justify-between gap-2">
                    <span
                      className={`rounded-md px-2 py-1 text-[10px] font-bold ${priorityStyles[card.priority]}`}
                    >
                      {card.priority}
                    </span>
                    <span className="truncate text-[10px] text-ink-500">
                      {card.assignee}
                    </span>
                  </div>
                  {!readOnly && (
                  <div className="mt-3 flex justify-between border-t border-(--color-border) pt-2 text-body-xs">
                    <button
                      className="font-bold text-ink-400 hover:text-brand-600 disabled:opacity-30"
                      disabled={columnIndex === 0}
                      onClick={() =>
                        moveCard(card.id, column.id, columns[columnIndex - 1].id)
                      }
                    >
                      ← Назад
                    </button>
                    <button
                      className="font-bold text-ink-400 hover:text-brand-600 disabled:opacity-30"
                      disabled={columnIndex === columns.length - 1}
                      onClick={() =>
                        moveCard(card.id, column.id, columns[columnIndex + 1].id)
                      }
                    >
                      Вперёд →
                    </button>
                  </div>
                  )}
                </article>
              ))}
            </div>

            {!readOnly && (
              <button
                className="mt-3 rounded-md px-2 py-2 text-left text-body-xs font-bold text-brand-600 hover:bg-white"
                onClick={() => setAddTo(column.id)}
              >
                + Добавить карточку
              </button>
            )}
          </div>
        ))}
      </div>

      {addTo && (
        <CardForm
          defaultAssignee={defaultAssignee}
          onClose={() => setAddTo(null)}
          onSave={(data) => addCard(addTo, data)}
        />
      )}
      {isColumnFormOpen && (
        <ColumnForm onClose={() => setColumnFormOpen(false)} onSave={addColumn} />
      )}
    </section>
  );
}

const inputClass =
  "mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500";

function CardForm({
  defaultAssignee,
  onClose,
  onSave,
}: {
  defaultAssignee: string;
  onClose: () => void;
  onSave: (data: Omit<Card, "id">) => void;
}) {
  const [form, setForm] = useState<Omit<Card, "id">>({
    title: "",
    description: "",
    priority: "Средний",
    assignee: defaultAssignee,
  });
  return (
    <Modal title="Новая карточка" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave(form);
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название
          <input
            className={inputClass}
            value={form.title}
            onChange={(event) => setForm({ ...form, title: event.target.value })}
            required
          />
        </label>
        <label className="block text-body-sm font-semibold text-ink-700">
          Описание
          <textarea
            className={`${inputClass} min-h-20`}
            value={form.description}
            onChange={(event) =>
              setForm({ ...form, description: event.target.value })
            }
          />
        </label>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="block text-body-sm font-semibold text-ink-700">
            Приоритет
            <select
              className={`${inputClass} bg-white`}
              value={form.priority}
              onChange={(event) =>
                setForm({ ...form, priority: event.target.value as Priority })
              }
            >
              <option>Низкий</option>
              <option>Средний</option>
              <option>Высокий</option>
            </select>
          </label>
          <label className="block text-body-sm font-semibold text-ink-700">
            Исполнитель
            <input
              className={inputClass}
              value={form.assignee}
              onChange={(event) =>
                setForm({ ...form, assignee: event.target.value })
              }
            />
          </label>
        </div>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Добавить карточку
        </button>
      </form>
    </Modal>
  );
}

function ColumnForm({
  onClose,
  onSave,
}: {
  onClose: () => void;
  onSave: (title: string) => void;
}) {
  const [title, setTitle] = useState("");
  return (
    <Modal title="Новая колонка" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave(title);
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название колонки
          <input
            className={inputClass}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="Например, Отложено"
            required
          />
        </label>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Создать колонку
        </button>
      </form>
    </Modal>
  );
}
