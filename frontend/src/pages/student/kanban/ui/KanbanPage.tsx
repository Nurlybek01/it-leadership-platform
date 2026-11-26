import { KanbanBoard, type Column } from "../../../../widgets/kanban/ui/KanbanBoard";

const studentColumns: Column[] = [
  {
    id: "todo",
    title: "К выполнению",
    accent: "bg-ink-400",
    cards: [
      {
        id: "s1",
        title: "Прочитать модуль «Команды и роли»",
        description: "Лекции и материалы по ролям Белбина.",
        priority: "Средний",
        assignee: "Я",
      },
      {
        id: "s2",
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
        id: "s3",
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
        id: "s4",
        title: "Личный план развития",
        description: "Отправлено преподавателю на проверку.",
        priority: "Средний",
        assignee: "Я",
      },
    ],
  },
  {
    id: "done",
    title: "Готово",
    accent: "bg-success-500",
    cards: [
      {
        id: "s5",
        title: "Пройти тест по коммуникации",
        description: "Результат: 9 из 10.",
        priority: "Низкий",
        assignee: "Я",
      },
    ],
  },
];

export function KanbanPage() {
  return (
    <KanbanBoard
      eyebrow="Раздел студента"
      title="Kanban-доска"
      initialColumns={studentColumns}
      defaultAssignee="Я"
    />
  );
}
