import type { Column } from "../ui/KanbanBoard";

/** Доска команды, как её отдаёт сервер. version 0 — ещё не сохранялась. */
export type TeamBoard = { version: number; columns: Column[] };

/**
 * Стартовое наполнение доски, пока команда её не сохраняла. Это демонстрационные
 * карточки: их видят и участники, и преподаватель; после первой правки доска
 * сохраняется в базе уже вместе с изменениями команды.
 */
export const defaultColumns: Column[] = [
  {
    id: "todo",
    title: "К выполнению",
    accent: "bg-ink-400",
    cards: [
      {
        id: "demo1",
        title: "Прочитать модуль «Команды и роли»",
        description: "Лекции и материалы по ролям Белбина.",
        priority: "Средний",
        assignee: "Команда",
      },
      {
        id: "demo2",
        title: "Выбрать тему командного проекта",
        description: "Согласовать с группой до пятницы.",
        priority: "Высокий",
        assignee: "Команда",
      },
    ],
  },
  {
    id: "progress",
    title: "В работе",
    accent: "bg-brand-500",
    cards: [
      {
        id: "demo3",
        title: "Написать Team Charter",
        description: "Цели, роли и правила работы команды.",
        priority: "Высокий",
        assignee: "Команда",
      },
    ],
  },
  {
    id: "review",
    title: "На проверке",
    accent: "bg-accent-500",
    cards: [
      {
        id: "demo4",
        title: "Личный план развития",
        description: "Отправлено преподавателю на проверку.",
        priority: "Средний",
        assignee: "Команда",
      },
    ],
  },
  {
    id: "done",
    title: "Готово",
    accent: "bg-success-500",
    cards: [
      {
        id: "demo5",
        title: "Пройти тест по коммуникации",
        description: "Результат: 9 из 10.",
        priority: "Низкий",
        assignee: "Команда",
      },
    ],
  },
];

export function columnsOf(board: TeamBoard): Column[] {
  return board.version === 0 ? defaultColumns : board.columns;
}
