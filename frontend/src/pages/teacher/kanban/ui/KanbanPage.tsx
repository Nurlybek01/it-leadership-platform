import { KanbanBoard, type Column } from "../../../../widgets/kanban/ui/KanbanBoard";

const teacherColumns: Column[] = [
  {
    id: "todo",
    title: "К выполнению",
    accent: "bg-ink-400",
    cards: [
      {
        id: "c1",
        title: "Подготовить лекцию по ADR",
        description: "Слайды и пример записи архитектурного решения.",
        priority: "Высокий",
        assignee: "Преподаватель",
      },
      {
        id: "c2",
        title: "Составить тест к модулю 5",
        description: "5 вопросов по форматам ретроспектив.",
        priority: "Средний",
        assignee: "Преподаватель",
      },
    ],
  },
  {
    id: "progress",
    title: "В работе",
    accent: "bg-brand-500",
    cards: [
      {
        id: "c3",
        title: "Записать видео про SBI",
        description: "Короткий ролик на 15 минут с примерами.",
        priority: "Средний",
        assignee: "Ассистент",
      },
    ],
  },
  {
    id: "review",
    title: "На проверке",
    accent: "bg-accent-500",
    cards: [
      {
        id: "c4",
        title: "Проверить работы по Team Charter",
        description: "12 работ ожидают обратной связи.",
        priority: "Высокий",
        assignee: "Преподаватель",
      },
    ],
  },
  {
    id: "done",
    title: "Готово",
    accent: "bg-success-500",
    cards: [
      {
        id: "c5",
        title: "Опубликовать модуль «Коммуникация»",
        description: "Все уроки и тест доступны студентам.",
        priority: "Низкий",
        assignee: "Преподаватель",
      },
    ],
  },
];

export function KanbanPage() {
  return (
    <KanbanBoard
      initialColumns={teacherColumns}
      defaultAssignee="Преподаватель"
    />
  );
}
